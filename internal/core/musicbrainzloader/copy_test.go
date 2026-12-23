package musicbrainzloader

import (
	"io"
	"strings"
	"testing"
)

func TestCopyReaderParsesRowsAndEscapes(t *testing.T) {
	input := "12\tname\\twith\\ttabs\t\\N\t\tt\n" +
		"13\tline\\nbreak\\\\slash\t\\N\t\tf"
	reader := newCopyReader(strings.NewReader(input))

	firstRow, err := reader.next()
	if err != nil {
		t.Fatalf("first row: %v", err)
	}
	if firstRow.fieldCount() != 5 {
		t.Fatalf("field count = %d, want 5", firstRow.fieldCount())
	}
	id, err := firstRow.integer(0)
	if err != nil || id != 12 {
		t.Fatalf("integer = %d, %v", id, err)
	}
	if got := firstRow.text(1); got != "name\twith\ttabs" {
		t.Fatalf("text = %q", got)
	}
	if _, hasValue, err := firstRow.nullableInteger(2); err != nil || hasValue {
		t.Fatalf("nullable integer = %v, %v", hasValue, err)
	}
	if got, err := firstRow.boolean(4); err != nil || !got {
		t.Fatalf("boolean = %v, %v", got, err)
	}

	secondRow, err := reader.next()
	if err != nil {
		t.Fatalf("second row: %v", err)
	}
	if got := secondRow.text(1); got != "line\nbreak\\slash" {
		t.Fatalf("escaped text = %q", got)
	}
	if got, err := secondRow.boolean(4); err != nil || got {
		t.Fatalf("boolean = %v, %v", got, err)
	}

	if _, err := reader.next(); err != io.EOF {
		t.Fatalf("final error = %v, want EOF", err)
	}
}

func TestCopyReaderRejectsIntegerOverflow(t *testing.T) {
	for _, input := range []string{
		"9223372036854775808",
		"-9223372036854775809",
		"999999999999999999999999999999",
	} {
		row := &copyRow{
			line:   []byte(input),
			fields: []copyField{{start: 0, end: len(input)}},
		}
		if _, err := row.integer(0); err == nil {
			t.Fatalf("integer(%q): got nil error, want overflow failure", input)
		}
	}
}

func TestUnescapeCopyTextOctalAndHex(t *testing.T) {
	if got := unescapeCopyText([]byte(`a\101\x42c`)); got != "aABc" {
		t.Fatalf("got %q, want %q", got, "aABc")
	}
}

func TestCopyReaderRejectsOversizeRow(t *testing.T) {
	input := strings.Repeat("x", maxCopyRowBytes+1) + "\n"
	reader := newCopyReader(strings.NewReader(input))

	if _, err := reader.next(); err == nil {
		t.Fatal("next: got nil, want row size error")
	}
}
