package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"kumabrainz/internal/core/db/migrate"
)

const expectedMusicBrainzSchemaSequence = "31"

// LoadOptions configures the data loading phase after schema migrations have been applied.
type LoadOptions struct {
	CoreArchivePath    string
	DerivedArchivePath string
}

// Load streams the core and derived MusicBrainz dumps into a freshly migrated database and builds the search index.
//
// A failed load can leave a partially populated database. Callers must discard the database on error.
func Load(ctx context.Context, database *sql.DB, options LoadOptions) error {
	if database == nil {
		return fmt.Errorf("[musicbrainzloader:Load] nil database")
	}
	if options.CoreArchivePath == "" {
		return fmt.Errorf("[musicbrainzloader:Load] core archive path is required")
	}
	if options.DerivedArchivePath == "" {
		return fmt.Errorf("[musicbrainzloader:Load] derived archive path is required")
	}

	builder := &builder{
		database:   database,
		genreNames: make(map[string]struct{}),
	}

	if err := validateEmptyDatabase(ctx, database); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] validate empty database: %w", err)
	}
	if err := builder.createStagingTables(ctx); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] create staging tables: %w", err)
	}

	coreMetadata, err := builder.loadCoreArchive(ctx, options.CoreArchivePath)
	if err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] load core archive: %w", err)
	}

	if err := builder.finishTracks(ctx); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] finish tracks: %w", err)
	}
	if err := builder.applyReleaseDates(ctx); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] apply release dates: %w", err)
	}

	if _, err := builder.loadDerivedArchive(ctx, options.DerivedArchivePath, coreMetadata.schemaSequence); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] load derived archive: %w", err)
	}

	if err := builder.buildRecordingSearch(ctx); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] build recording search: %w", err)
	}

	schemaVersion, err := migrate.LatestSequence(ctx, database)
	if err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] read schema version: %w", err)
	}
	if schemaVersion < 1 {
		return fmt.Errorf("[musicbrainzloader:Load] schema version must be positive, got %d", schemaVersion)
	}

	if err := builder.writeMetadata(ctx, coreMetadata, schemaVersion); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] write metadata: %w", err)
	}

	if _, err := database.ExecContext(ctx, optimizeRecordingSearchQuery); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] optimize recording search: %w", err)
	}
	if _, err := database.ExecContext(ctx, analyzeQuery); err != nil {
		return fmt.Errorf("[musicbrainzloader:Load] analyze database: %w", err)
	}

	return nil
}

type builder struct {
	database   *sql.DB
	genreNames map[string]struct{}
}

func validateEmptyDatabase(ctx context.Context, database *sql.DB) error {
	var notEmpty int
	if err := database.QueryRowContext(ctx, checkDatabaseEmptyQuery).Scan(&notEmpty); err != nil {
		return fmt.Errorf("[musicbrainzloader:validateEmptyDatabase] query tables: %w", err)
	}
	if notEmpty != 0 {
		return fmt.Errorf("[musicbrainzloader:validateEmptyDatabase] database is not empty")
	}

	return nil
}

func (builder *builder) createStagingTables(ctx context.Context) error {
	return builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		if _, err := transaction.ExecContext(ctx, createStagedTracksQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:createStagingTables] create staged_tracks: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, createStagedReleaseDatesQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:createStagingTables] create staged_release_dates: %w", err)
		}

		return nil
	})
}

func (builder *builder) writeMetadata(ctx context.Context, metadata archiveMetadata, schemaVersion int64) error {
	return builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertMetadataQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:writeMetadata] prepare metadata insert: %w", err)
		}
		defer statement.Close()

		entries := []struct {
			key   string
			value string
		}{
			{key: "sqlite_schema_version", value: strconv.FormatInt(schemaVersion, 10)},
			{key: "source_timestamp", value: metadata.timestamp},
			{key: "source_schema_sequence", value: metadata.schemaSequence},
			{key: "source_replication_sequence", value: metadata.replicationSequence},
		}
		for _, entry := range entries {
			if _, err := statement.Exec(entry.key, entry.value); err != nil {
				return fmt.Errorf("[musicbrainzloader:writeMetadata] insert metadata %s: %w", entry.key, err)
			}
		}

		return nil
	})
}

func validateArchiveMetadata(metadata archiveMetadata) error {
	if metadata.schemaSequence == "" {
		return fmt.Errorf("[musicbrainzloader:validateArchiveMetadata] missing dump schema sequence")
	}
	if metadata.timestamp == "" {
		return fmt.Errorf("[musicbrainzloader:validateArchiveMetadata] missing dump timestamp")
	}
	if metadata.replicationSequence == "" {
		return fmt.Errorf("[musicbrainzloader:validateArchiveMetadata] missing replication sequence")
	}

	return nil
}

func validateCoreArchiveMetadata(metadata archiveMetadata) error {
	if err := validateArchiveMetadata(metadata); err != nil {
		return err
	}
	if metadata.schemaSequence != expectedMusicBrainzSchemaSequence {
		return fmt.Errorf(
			"[musicbrainzloader:validateCoreArchiveMetadata] unsupported dump schema sequence %q, want %s",
			metadata.schemaSequence,
			expectedMusicBrainzSchemaSequence,
		)
	}

	return nil
}
