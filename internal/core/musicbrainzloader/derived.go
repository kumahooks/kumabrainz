package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
	"io"
)

func (builder *builder) loadDerivedArchive(
	ctx context.Context,
	archivePath string,
	expectedSchemaSequence string,
) (archiveMetadata, error) {
	metadata, err := walkArchive(ctx, archivePath, func(tableName string, reader io.Reader) error {
		switch tableName {
		case "recording_tag":
			return builder.loadRecordingTags(ctx, reader)
		case "release_tag":
			return builder.loadReleaseTags(ctx, reader)
		case "tag":
			return builder.loadTags(ctx, reader)
		default:
			return nil
		}
	})
	if err != nil {
		return metadata, err
	}

	if err := validateArchiveMetadata(metadata); err != nil {
		return metadata, err
	}
	if metadata.schemaSequence != expectedSchemaSequence {
		return metadata, fmt.Errorf(
			"[musicbrainzloader:loadDerivedArchive] schema sequence mismatch: core=%s derived=%s",
			expectedSchemaSequence,
			metadata.schemaSequence,
		)
	}

	return metadata, nil
}

func (builder *builder) loadRecordingTags(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertRecordingTagQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadRecordingTags] prepare recording_tags insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 4, func(row *copyRow) error {
			count, err := row.integer(2)
			if err != nil {
				return err
			}
			if count <= 0 {
				return nil
			}
			recordingID, err := row.integer(0)
			if err != nil {
				return err
			}
			tagID, err := row.integer(1)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(recordingID, tagID); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadRecordingTags] insert recording tag: %w", err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadRecordingTags", "recording_tags")
	return nil
}

func (builder *builder) loadReleaseTags(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertReleaseTagQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadReleaseTags] prepare release_tags insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 4, func(row *copyRow) error {
			count, err := row.integer(2)
			if err != nil {
				return err
			}
			if count <= 0 {
				return nil
			}
			releaseID, err := row.integer(0)
			if err != nil {
				return err
			}
			tagID, err := row.integer(1)
			if err != nil {
				return err
			}
			if _, err := statement.Exec(releaseID, tagID); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadReleaseTags] insert release tag: %w", err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadReleaseTags", "release_tags")
	return nil
}

func (builder *builder) loadTags(ctx context.Context, reader io.Reader) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertTagQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:loadTags] prepare tags insert: %w", err)
		}
		defer statement.Close()

		err = forEachRow(ctx, reader, 3, func(row *copyRow) error {
			id, err := row.integer(0)
			if err != nil {
				return err
			}
			name := row.text(1)
			isGenre := 0
			if _, exists := builder.genreNames[name]; exists {
				isGenre = 1
			}
			if _, err := statement.Exec(id, name, isGenre); err != nil {
				return fmt.Errorf("[musicbrainzloader:loadTags] insert tag %d: %w", id, err)
			}

			return nil
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:loadTags", "tags")
	return nil
}
