package musicbrainzloader

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"kumabrainz/internal/core/db/sqlite"
)

func TestFinishTracksFiltersTracksAndBuildsRecordingReleases(t *testing.T) {
	database := openTrackTestDatabase(t)
	defer database.Close()

	setupTrackTestSchema(t, database)

	if _, err := database.Exec(
		`INSERT INTO media (release_id, position, id) VALUES (?, ?, ?)`,
		10,
		1,
		100,
	); err != nil {
		t.Fatalf("insert media: %v", err)
	}

	stagedRows := []struct {
		id            int64
		musicbrainzID string
		mediumID      int64
		position      int64
		number        string
		title         string
		recordingID   int64
		isDataTrack   int64
	}{
		{id: 1, musicbrainzID: "t1", mediumID: 100, position: 1, number: "1", title: "One", recordingID: 1000},
		{id: 2, musicbrainzID: "t2", mediumID: 100, position: 0, number: "0", title: "Pregap", recordingID: 1001},
		{
			id:            3,
			musicbrainzID: "t3",
			mediumID:      100,
			position:      2,
			number:        "2",
			title:         "Data",
			recordingID:   1002,
			isDataTrack:   1,
		},
		{id: 4, musicbrainzID: "t4", mediumID: 100, position: 3, number: "3", title: "Duplicate", recordingID: 1000},
	}
	for _, row := range stagedRows {
		if _, err := database.Exec(
			insertStagedTrackQuery,
			row.id,
			row.musicbrainzID,
			row.mediumID,
			row.position,
			row.number,
			row.title,
			row.recordingID,
			row.isDataTrack,
		); err != nil {
			t.Fatalf("insert staged track: %v", err)
		}
	}

	builder := &builder{database: database}
	if err := builder.finishTracks(context.Background()); err != nil {
		t.Fatalf("finishTracks: %v", err)
	}

	var trackCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM tracks`).Scan(&trackCount); err != nil {
		t.Fatalf("count tracks: %v", err)
	}
	if trackCount != 2 {
		t.Fatalf("track count: got %d, want 2", trackCount)
	}

	var recordingReleaseCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM recording_releases`).Scan(&recordingReleaseCount); err != nil {
		t.Fatalf("count recording_releases: %v", err)
	}
	if recordingReleaseCount != 3 {
		t.Fatalf("recording_release count: got %d, want 3", recordingReleaseCount)
	}

	for _, objectName := range []string{"staged_tracks", "build_media_id_idx"} {
		var foundName string
		err := database.QueryRow(
			`SELECT name FROM sqlite_master WHERE name = ?`,
			objectName,
		).Scan(&foundName)
		if err == nil {
			t.Fatalf("%s: got present, want absent", objectName)
		}
		if err != sql.ErrNoRows {
			t.Fatalf("query sqlite_master for %s: %v", objectName, err)
		}
	}
}

func TestFinishTracksRejectsUnknownMedium(t *testing.T) {
	database := openTrackTestDatabase(t)
	defer database.Close()

	setupTrackTestSchema(t, database)

	if _, err := database.Exec(
		insertStagedTrackQuery,
		1,
		"t1",
		999,
		1,
		"1",
		"One",
		1000,
		0,
	); err != nil {
		t.Fatalf("insert staged track: %v", err)
	}

	builder := &builder{database: database}
	err := builder.finishTracks(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unknown medium 999") {
		t.Fatalf("finishTracks: got %v, want unknown medium error", err)
	}
}

func openTrackTestDatabase(t *testing.T) *sql.DB {
	t.Helper()

	database, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	return database
}

func setupTrackTestSchema(t *testing.T, database *sql.DB) {
	t.Helper()

	for _, statement := range []string{
		`CREATE TABLE media (
			release_id INTEGER NOT NULL,
			position INTEGER NOT NULL,
			id INTEGER NOT NULL,
			PRIMARY KEY (release_id, position, id)
		) WITHOUT ROWID`,
		`CREATE TABLE tracks (
			medium_id INTEGER NOT NULL,
			position INTEGER NOT NULL,
			id INTEGER NOT NULL,
			musicbrainz_id TEXT NOT NULL,
			number TEXT NOT NULL,
			title TEXT NOT NULL,
			recording_id INTEGER NOT NULL,
			PRIMARY KEY (medium_id, position, id)
		) WITHOUT ROWID`,
		`CREATE TABLE recording_releases (
			recording_id INTEGER NOT NULL,
			release_id INTEGER NOT NULL,
			PRIMARY KEY (recording_id, release_id)
		) WITHOUT ROWID`,
		createStagedTracksQuery,
	} {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("setup schema: %v", err)
		}
	}
}
