package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const recordingSearchBatchSize = 50000

type searchRecording struct {
	id    int64
	title string
}

func (builder *builder) buildRecordingSearch(ctx context.Context) error {
	var lastRecordingID int64

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		recordings, err := builder.loadRecordingSearchBatch(ctx, lastRecordingID)
		if err != nil {
			return err
		}
		if len(recordings) == 0 {
			break
		}

		batchLastRecordingID := recordings[len(recordings)-1].id

		artistTexts, err := builder.loadArtistSearchTexts(ctx, lastRecordingID, batchLastRecordingID)
		if err != nil {
			return err
		}

		releaseTexts, err := builder.loadReleaseSearchTexts(ctx, lastRecordingID, batchLastRecordingID)
		if err != nil {
			return err
		}

		if err := builder.insertRecordingSearchBatch(ctx, recordings, artistTexts, releaseTexts); err != nil {
			return err
		}

		lastRecordingID = batchLastRecordingID
	}

	logTableLoaded(ctx, "musicbrainzloader:buildRecordingSearch", "recording_search")
	return nil
}

func (builder *builder) loadRecordingSearchBatch(
	ctx context.Context,
	lastRecordingID int64,
) ([]searchRecording, error) {
	rows, err := builder.database.QueryContext(
		ctx,
		selectRecordingSearchBatchQuery,
		lastRecordingID,
		recordingSearchBatchSize,
	)
	if err != nil {
		return nil, fmt.Errorf("[musicbrainzloader:loadRecordingSearchBatch] query recording batch: %w", err)
	}
	defer rows.Close()

	recordings := make([]searchRecording, 0, recordingSearchBatchSize)
	for rows.Next() {
		var recording searchRecording
		if err := rows.Scan(&recording.id, &recording.title); err != nil {
			return nil, fmt.Errorf("[musicbrainzloader:loadRecordingSearchBatch] scan recording batch: %w", err)
		}
		recordings = append(recordings, recording)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[musicbrainzloader:loadRecordingSearchBatch] iterate recording batch: %w", err)
	}

	return recordings, nil
}

func (builder *builder) loadArtistSearchTexts(
	ctx context.Context,
	lastRecordingID int64,
	batchLastRecordingID int64,
) (map[int64]string, error) {
	rows, err := builder.database.QueryContext(
		ctx,
		selectArtistSearchTextQuery,
		lastRecordingID,
		batchLastRecordingID,
	)
	if err != nil {
		return nil, fmt.Errorf("[musicbrainzloader:loadArtistSearchTexts] query artist search texts: %w", err)
	}
	defer rows.Close()

	texts := make(map[int64]string)
	var currentRecordingID int64 = -1
	var currentText strings.Builder

	flush := func() {
		if currentRecordingID != -1 {
			texts[currentRecordingID] = currentText.String()
		}
	}

	for rows.Next() {
		var recordingID int64
		var creditedName string
		var artistName string
		if err := rows.Scan(&recordingID, &creditedName, &artistName); err != nil {
			return nil, fmt.Errorf("[musicbrainzloader:loadArtistSearchTexts] scan artist search text: %w", err)
		}

		if recordingID != currentRecordingID {
			flush()
			currentRecordingID = recordingID
			currentText.Reset()
		}

		appendSearchValue(&currentText, creditedName)
		if artistName != creditedName {
			appendSearchValue(&currentText, artistName)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[musicbrainzloader:loadArtistSearchTexts] iterate artist search texts: %w", err)
	}
	flush()

	return texts, nil
}

func (builder *builder) loadReleaseSearchTexts(
	ctx context.Context,
	lastRecordingID int64,
	batchLastRecordingID int64,
) (map[int64]string, error) {
	rows, err := builder.database.QueryContext(
		ctx,
		selectReleaseSearchTextQuery,
		lastRecordingID,
		batchLastRecordingID,
	)
	if err != nil {
		return nil, fmt.Errorf("[musicbrainzloader:loadReleaseSearchTexts] query release search texts: %w", err)
	}
	defer rows.Close()

	texts := make(map[int64]string)
	var currentRecordingID int64 = -1
	var currentText strings.Builder
	seenTitles := make(map[string]struct{})

	flush := func() {
		if currentRecordingID != -1 {
			texts[currentRecordingID] = currentText.String()
		}
	}

	for rows.Next() {
		var recordingID int64
		var title string
		if err := rows.Scan(&recordingID, &title); err != nil {
			return nil, fmt.Errorf("[musicbrainzloader:loadReleaseSearchTexts] scan release search text: %w", err)
		}

		if recordingID != currentRecordingID {
			flush()
			currentRecordingID = recordingID
			currentText.Reset()
			clear(seenTitles)
		}

		if title == "" {
			continue
		}
		if _, exists := seenTitles[title]; exists {
			continue
		}
		seenTitles[title] = struct{}{}
		appendSearchValue(&currentText, title)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[musicbrainzloader:loadReleaseSearchTexts] iterate release search texts: %w", err)
	}
	flush()

	return texts, nil
}

func appendSearchValue(text *strings.Builder, value string) {
	if value == "" {
		return
	}
	if text.Len() > 0 {
		text.WriteByte(' ')
	}
	text.WriteString(value)
}

func (builder *builder) insertRecordingSearchBatch(
	ctx context.Context,
	recordings []searchRecording,
	artistTexts map[int64]string,
	releaseTexts map[int64]string,
) error {
	return builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		statement, err := transaction.PrepareContext(ctx, insertRecordingSearchQuery)
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:insertRecordingSearchBatch] prepare recording_search insert: %w", err)
		}
		defer statement.Close()

		for _, recording := range recordings {
			if _, err := statement.Exec(
				recording.id,
				recording.title,
				artistTexts[recording.id],
				releaseTexts[recording.id],
			); err != nil {
				return fmt.Errorf(
					"[musicbrainzloader:insertRecordingSearchBatch] insert recording search %d: %w",
					recording.id,
					err,
				)
			}
		}

		return nil
	})
}
