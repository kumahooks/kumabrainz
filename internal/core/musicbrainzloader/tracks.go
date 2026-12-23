package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
)

func (builder *builder) finishTracks(ctx context.Context) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		if _, err := transaction.ExecContext(ctx, createMediaIDIndexQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:finishTracks] create media id index: %w", err)
		}

		var unknownMediumID int64
		err := transaction.QueryRowContext(ctx, findUnknownStagedTrackMediumQuery).Scan(&unknownMediumID)
		if err == nil {
			return fmt.Errorf("[musicbrainzloader:finishTracks] unknown medium %d", unknownMediumID)
		}
		if err != sql.ErrNoRows {
			return fmt.Errorf("[musicbrainzloader:finishTracks] validate staged track mediums: %w", err)
		}

		if _, err := transaction.ExecContext(ctx, insertRecordingReleasesFromStagedTracksQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:finishTracks] populate recording_releases: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, insertTracksFromStagedTracksQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:finishTracks] populate tracks: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, dropMediaIDIndexQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:finishTracks] drop media id index: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, dropStagedTracksQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:finishTracks] drop staged_tracks: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:finishTracks", "tracks")
	return nil
}
