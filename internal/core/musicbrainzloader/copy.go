package musicbrainzloader

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
)

// maxCopyRowBytes bounds a single PostgreSQL COPY text row.
const maxCopyRowBytes = 16 << 20

// copyReader parses PostgreSQL COPY text rows directly from a stream.
type copyReader struct {
	reader    *bufio.Reader
	line      []byte
	fields    []copyField
	row       copyRow
	rowNumber int64
}

type copyField struct {
	start int
	end   int
}

// copyRow exposes one parsed COPY text row. The row owns no memory and is valid until the next read.
type copyRow struct {
	line   []byte
	fields []copyField
	number int64
}

func newCopyReader(reader io.Reader) *copyReader {
	return &copyReader{
		reader: bufio.NewReaderSize(reader, 1<<20),
	}
}

// next returns the next COPY row or io.EOF when the table is exhausted.
func (copyReader *copyReader) next() (*copyRow, error) {
	copyReader.line = copyReader.line[:0]

	for {
		fragment, err := copyReader.reader.ReadSlice('\n')
		copyReader.line = append(copyReader.line, fragment...)
		if len(copyReader.line) > maxCopyRowBytes {
			return nil, fmt.Errorf(
				"[musicbrainzloader:copyReader.next] row %d exceeds %d bytes",
				copyReader.rowNumber+1,
				maxCopyRowBytes,
			)
		}

		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			if len(copyReader.line) == 0 {
				return nil, io.EOF
			}

			break
		}
		if err != nil {
			return nil, err
		}

		break
	}

	line := copyReader.line
	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
	}
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	copyReader.line = line

	copyReader.fields = copyReader.fields[:0]
	fieldStart := 0
	for index, currentByte := range line {
		if currentByte != '\t' {
			continue
		}

		copyReader.fields = append(copyReader.fields, copyField{start: fieldStart, end: index})
		fieldStart = index + 1
	}
	copyReader.fields = append(copyReader.fields, copyField{start: fieldStart, end: len(line)})

	copyReader.rowNumber++
	copyReader.row.line = line
	copyReader.row.fields = copyReader.fields
	copyReader.row.number = copyReader.rowNumber

	return &copyReader.row, nil
}

// raw returns the raw bytes of the field at index, or nil when the index is out of range.
func (row *copyRow) raw(index int) []byte {
	if index < 0 || index >= len(row.fields) {
		return nil
	}

	field := row.fields[index]
	return row.line[field.start:field.end]
}

// fieldCount returns the number of tab-separated fields in the row.
func (row *copyRow) fieldCount() int {
	return len(row.fields)
}

// text returns the unescaped text value of a field.
func (row *copyRow) text(index int) string {
	raw := row.raw(index)
	if len(raw) == 0 || isNullField(raw) {
		return ""
	}

	if !bytes.Contains(raw, []byte{'\\'}) {
		return string(raw)
	}

	return unescapeCopyText(raw)
}

// integer parses a required integer field.
func (row *copyRow) integer(index int) (int64, error) {
	raw := row.raw(index)
	if isNullField(raw) {
		return 0, fmt.Errorf("[musicbrainzloader:copyRow.integer] field %d is NULL", index)
	}

	value, ok := parseInteger(raw)
	if !ok {
		return 0, fmt.Errorf("[musicbrainzloader:copyRow.integer] field %d is not an integer", index)
	}

	return value, nil
}

// nullableInteger parses an optional integer field.
func (row *copyRow) nullableInteger(index int) (int64, bool, error) {
	raw := row.raw(index)
	if isNullField(raw) {
		return 0, false, nil
	}

	value, ok := parseInteger(raw)
	if !ok {
		return 0, false, fmt.Errorf("[musicbrainzloader:copyRow.nullableInteger] field %d is not an integer", index)
	}

	return value, true, nil
}

// boolean parses a PostgreSQL boolean field.
func (row *copyRow) boolean(index int) (bool, error) {
	raw := row.raw(index)
	if len(raw) == 1 {
		switch raw[0] {
		case 't':
			return true, nil
		case 'f':
			return false, nil
		}
	}

	return false, fmt.Errorf("[musicbrainzloader:copyRow.boolean] field %d is not a boolean", index)
}

func isNullField(raw []byte) bool {
	return len(raw) == 2 && raw[0] == '\\' && raw[1] == 'N'
}

func parseInteger(raw []byte) (int64, bool) {
	if len(raw) == 0 {
		return 0, false
	}

	value, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return 0, false
	}

	return value, true
}

func unescapeCopyText(raw []byte) string {
	unescaped := make([]byte, 0, len(raw))

	for index := 0; index < len(raw); index++ {
		currentByte := raw[index]
		if currentByte != '\\' {
			unescaped = append(unescaped, currentByte)
			continue
		}

		index++
		if index >= len(raw) {
			unescaped = append(unescaped, '\\')
			break
		}

		switch raw[index] {
		case 'b':
			unescaped = append(unescaped, '\b')
		case 'f':
			unescaped = append(unescaped, '\f')
		case 'n':
			unescaped = append(unescaped, '\n')
		case 'r':
			unescaped = append(unescaped, '\r')
		case 't':
			unescaped = append(unescaped, '\t')
		case 'v':
			unescaped = append(unescaped, '\v')
		case '\\':
			unescaped = append(unescaped, '\\')
		case 'x':
			value := 0
			digits := 0
			for digits < 2 && index+1 < len(raw) && isHexDigit(raw[index+1]) {
				index++
				value = value*16 + hexValue(raw[index])
				digits++
			}

			if digits == 0 {
				unescaped = append(unescaped, 'x')
			} else {
				unescaped = append(unescaped, byte(value))
			}
		default:
			if raw[index] >= '0' && raw[index] <= '7' {
				value := int(raw[index] - '0')
				digits := 1
				for digits < 3 && index+1 < len(raw) && raw[index+1] >= '0' && raw[index+1] <= '7' {
					index++
					value = value*8 + int(raw[index]-'0')
					digits++
				}

				unescaped = append(unescaped, byte(value))
			} else {
				unescaped = append(unescaped, raw[index])
			}
		}
	}

	return string(unescaped)
}

func isHexDigit(currentByte byte) bool {
	return (currentByte >= '0' && currentByte <= '9') || (currentByte >= 'a' && currentByte <= 'f') ||
		(currentByte >= 'A' && currentByte <= 'F')
}

func hexValue(currentByte byte) int {
	switch {
	case currentByte >= '0' && currentByte <= '9':
		return int(currentByte - '0')
	case currentByte >= 'a' && currentByte <= 'f':
		return int(currentByte-'a') + 10
	default:
		return int(currentByte-'A') + 10
	}
}
