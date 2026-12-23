package musicbrainzloader

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

type archiveMetadata struct {
	timestamp           string
	schemaSequence      string
	replicationSequence string
}

type tableHandler func(tableName string, reader io.Reader) error

// walkArchive streams a MusicBrainz tar archive, parsing metadata files and handing needed tables to handleTable.
func walkArchive(ctx context.Context, archivePath string, handleTable tableHandler) (archiveMetadata, error) {
	var metadata archiveMetadata

	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] open %s: %w", archivePath, err)
	}
	defer archiveFile.Close()

	bufferedFile := bufio.NewReaderSize(archiveFile, 1<<20)
	magic, err := bufferedFile.Peek(3)
	if err != nil && err != io.EOF {
		return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] peek %s: %w", archivePath, err)
	}

	var decompressedReader io.Reader = bufferedFile
	if bytes.Equal(magic, []byte("BZh")) {
		decompressedReader = bzip2.NewReader(bufferedFile)
	}

	tarReader := tar.NewReader(decompressedReader)
	for {
		if err := ctx.Err(); err != nil {
			return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] %w", err)
		}

		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] read tar header: %w", err)
		}
		if header.FileInfo().IsDir() {
			continue
		}

		entryName := path.Clean(header.Name)
		if tableName, found := strings.CutPrefix(entryName, "mbdump/"); found {
			if err = handleTable(tableName, tarReader); err != nil {
				return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] table %s: %w", tableName, err)
			}

			continue
		}

		switch entryName {
		case "TIMESTAMP":
			metadata.timestamp, err = readMetadataValue(tarReader)
			if err != nil {
				return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] read TIMESTAMP: %w", err)
			}
		case "SCHEMA_SEQUENCE":
			metadata.schemaSequence, err = readMetadataValue(tarReader)
			if err != nil {
				return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] read SCHEMA_SEQUENCE: %w", err)
			}
		case "REPLICATION_SEQUENCE":
			metadata.replicationSequence, err = readMetadataValue(tarReader)
			if err != nil {
				return metadata, fmt.Errorf("[musicbrainzloader:walkArchive] read REPLICATION_SEQUENCE: %w", err)
			}
		}
	}

	return metadata, nil
}

func readMetadataValue(reader io.Reader) (string, error) {
	value, err := io.ReadAll(io.LimitReader(reader, 4096))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(value)), nil
}
