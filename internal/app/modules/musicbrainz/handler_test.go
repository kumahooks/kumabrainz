package musicbrainz

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"

	"kumabrainz/internal/app/migrations"
	musicbrainzrepository "kumabrainz/internal/app/repositories/musicbrainz"
	musicbrainzservice "kumabrainz/internal/app/services/musicbrainz"
	"kumabrainz/internal/core/db/migrate"
	"kumabrainz/internal/core/db/sqlite"
)

func TestSearchRecordings(t *testing.T) {
	router := newTestRouter(t)

	query := url.Values{}
	query.Set("query", `recording:"Song Title" AND artist:"Credited" AND release:"Album Title"`)
	query.Set("limit", "5")
	query.Set("fmt", "json")

	recorder := performRequest(t, router, "/ws/2/recording/?"+query.Encode())
	if recorder.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("content type: got %q, want application/json", recorder.Header().Get("Content-Type"))
	}

	var result musicbrainzservice.SearchResult
	decodeResponse(t, recorder, &result)
	if len(result.Recordings) != 1 {
		t.Fatalf("recordings: got %d, want 1", len(result.Recordings))
	}

	recording := result.Recordings[0]
	if recording.ID != "recording-1" || recording.Title != "Song Title" || recording.Score != 100 {
		t.Fatalf("recording identity: got %+v", recording)
	}
	if len(recording.ArtistCredit) != 2 {
		t.Fatalf("artist credit: got %d, want 2", len(recording.ArtistCredit))
	}
	if recording.ArtistCredit[0].Name != "Credited One" || recording.ArtistCredit[0].JoinPhrase != " & " {
		t.Fatalf("first artist credit: got %+v", recording.ArtistCredit[0])
	}
	if recording.ArtistCredit[0].Artist.ID != "artist-1" || recording.ArtistCredit[0].Artist.Name != "Artist One" {
		t.Fatalf("first artist: got %+v", recording.ArtistCredit[0].Artist)
	}
	if len(recording.Releases) != 2 {
		t.Fatalf("releases: got %d, want 2", len(recording.Releases))
	}
	if recording.Releases[0].ID != "release-1" ||
		recording.Releases[0].Date != "2020-01-02" ||
		recording.Releases[0].Status != "Official" {
		t.Fatalf("first release: got %+v", recording.Releases[0])
	}
	if recording.Releases[1].ID != "release-2" || recording.Releases[1].Date != "" {
		t.Fatalf("second release: got %+v", recording.Releases[1])
	}
}

func TestRecordingLookup(t *testing.T) {
	router := newTestRouter(t)

	recorder := performRequest(
		t,
		router,
		"/ws/2/recording/recording-1?inc=artist-credits%20releases%20genres%20tags&fmt=json",
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var recording musicbrainzservice.Recording
	decodeResponse(t, recorder, &recording)
	if recording.ID != "recording-1" || recording.Title != "Song Title" {
		t.Fatalf("recording identity: got %+v", recording)
	}
	if len(recording.ArtistCredit) != 2 {
		t.Fatalf("artist credit: got %d, want 2", len(recording.ArtistCredit))
	}
	if len(recording.Releases) != 2 || recording.Releases[0].ID != "release-1" {
		t.Fatalf("releases: got %+v", recording.Releases)
	}
	if len(recording.Genres) != 1 || recording.Genres[0].Name != "rock" {
		t.Fatalf("genres: got %+v", recording.Genres)
	}
	if len(recording.Tags) != 2 || recording.Tags[0].Name != "mood" || recording.Tags[1].Name != "rock" {
		t.Fatalf("tags: got %+v", recording.Tags)
	}
}

func TestReleaseLookup(t *testing.T) {
	router := newTestRouter(t)

	recorder := performRequest(
		t,
		router,
		"/ws/2/release/release-1?inc=artist-credits%20labels%20recordings%20genres%20tags&fmt=json",
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d, body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var release musicbrainzservice.Release
	decodeResponse(t, recorder, &release)
	if release.ID != "release-1" || release.Title != "Album Title" || release.Date != "2020-01-02" {
		t.Fatalf("release identity: got %+v", release)
	}
	if len(release.ArtistCredit) != 2 {
		t.Fatalf("artist credit: got %d, want 2", len(release.ArtistCredit))
	}
	if len(release.LabelInfo) != 2 {
		t.Fatalf("label info: got %d, want 2", len(release.LabelInfo))
	}
	if release.LabelInfo[0].Label == nil ||
		release.LabelInfo[0].Label.ID != "label-1" ||
		release.LabelInfo[0].Label.Name != "Label One" {
		t.Fatalf("first label: got %+v", release.LabelInfo[0].Label)
	}
	if release.LabelInfo[1].Label != nil {
		t.Fatalf("second label: got %+v, want nil", release.LabelInfo[1].Label)
	}
	if len(release.Media) != 1 {
		t.Fatalf("media: got %d, want 1", len(release.Media))
	}

	medium := release.Media[0]
	if medium.Position != 1 || medium.TrackCount != 1 || len(medium.Tracks) != 1 {
		t.Fatalf("medium: got %+v", medium)
	}
	track := medium.Tracks[0]
	if track.ID != "track-1" ||
		track.Position != 1 ||
		track.Number != "1" ||
		track.Title != "Track Title" ||
		track.Recording.ID != "recording-1" {
		t.Fatalf("track: got %+v", track)
	}
	if len(release.Genres) != 1 || release.Genres[0].Name != "rock" {
		t.Fatalf("genres: got %+v", release.Genres)
	}
	if len(release.Tags) != 2 || release.Tags[0].Name != "mood" || release.Tags[1].Name != "rock" {
		t.Fatalf("tags: got %+v", release.Tags)
	}
}

func TestHandlerErrors(t *testing.T) {
	router := newTestRouter(t)

	tests := []struct {
		name           string
		target         string
		expectedStatus int
	}{
		{name: "invalid query", target: "/ws/2/recording/?query=bad", expectedStatus: http.StatusBadRequest},
		{
			name:           "invalid limit",
			target:         "/ws/2/recording/?query=recording%3A%22Song%22&limit=abc",
			expectedStatus: http.StatusBadRequest,
		},
		{name: "missing recording", target: "/ws/2/recording/missing", expectedStatus: http.StatusNotFound},
		{name: "missing release", target: "/ws/2/release/missing", expectedStatus: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performRequest(t, router, test.target)
			if recorder.Code != test.expectedStatus {
				t.Fatalf("status: got %d, want %d, body=%s", recorder.Code, test.expectedStatus, recorder.Body.String())
			}
		})
	}
}

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()

	database, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	if err := migrate.Apply(
		context.Background(),
		database,
		sqlite.Dialect{},
		migrations.MusicBrainzSource(),
	); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	seedTestData(t, database)

	repository := musicbrainzrepository.NewRepository(database)
	service := musicbrainzservice.NewService(repository)
	handler := NewHandler(service)

	router := chi.NewRouter()
	Routes(handler)(router)

	return router
}

func seedTestData(t *testing.T, database *sql.DB) {
	t.Helper()

	statements := []string{
		`INSERT INTO artists (id, musicbrainz_id, name) VALUES (1, 'artist-1', 'Artist One')`,
		`INSERT INTO artists (id, musicbrainz_id, name) VALUES (2, 'artist-2', 'Artist Two')`,
		`INSERT INTO artist_credit_entries (artist_credit_id, position, artist_id, credited_name, join_phrase) VALUES (10, 0, 1, 'Credited One', ' & ')`,
		`INSERT INTO artist_credit_entries (artist_credit_id, position, artist_id, credited_name, join_phrase) VALUES (10, 1, 2, 'Credited Two', '')`,
		`INSERT INTO recordings (id, musicbrainz_id, title, artist_credit_id) VALUES (100, 'recording-1', 'Song Title', 10)`,
		`INSERT INTO recordings (id, musicbrainz_id, title, artist_credit_id) VALUES (101, 'recording-2', 'Other Song', 10)`,
		`INSERT INTO release_statuses (id, name) VALUES (1, 'Official')`,
		`INSERT INTO releases (id, musicbrainz_id, title, artist_credit_id, status_id, date_year, date_month, date_day) VALUES (200, 'release-1', 'Album Title', 10, 1, 2020, 1, 2)`,
		`INSERT INTO releases (id, musicbrainz_id, title, artist_credit_id, status_id, date_year, date_month, date_day) VALUES (201, 'release-2', 'Later Album', 10, NULL, NULL, NULL, NULL)`,
		`INSERT INTO recording_releases (recording_id, release_id) VALUES (100, 200)`,
		`INSERT INTO recording_releases (recording_id, release_id) VALUES (100, 201)`,
		`INSERT INTO labels (id, musicbrainz_id, name) VALUES (300, 'label-1', 'Label One')`,
		`INSERT INTO release_labels (release_id, position, label_id) VALUES (200, 0, 300)`,
		`INSERT INTO release_labels (release_id, position, label_id) VALUES (200, 1, NULL)`,
		`INSERT INTO media (release_id, position, id) VALUES (200, 1, 400)`,
		`INSERT INTO tracks (medium_id, position, id, musicbrainz_id, number, title, recording_id) VALUES (400, 1, 500, 'track-1', '1', 'Track Title', 100)`,
		`INSERT INTO tags (id, name, is_genre) VALUES (600, 'rock', 1)`,
		`INSERT INTO tags (id, name, is_genre) VALUES (601, 'mood', 0)`,
		`INSERT INTO recording_tags (recording_id, tag_id) VALUES (100, 600)`,
		`INSERT INTO recording_tags (recording_id, tag_id) VALUES (100, 601)`,
		`INSERT INTO release_tags (release_id, tag_id) VALUES (200, 600)`,
		`INSERT INTO release_tags (release_id, tag_id) VALUES (200, 601)`,
		`INSERT INTO recording_search (rowid, title, artist, release) VALUES (100, 'Song Title', 'Credited One Artist One Credited Two Artist Two', 'Album Title Later Album')`,
		`INSERT INTO recording_search (rowid, title, artist, release) VALUES (101, 'Other Song', 'Credited One Artist One Credited Two Artist Two', 'Later Album')`,
	}

	for _, statement := range statements {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("seed statement: %v", err)
		}
	}
}

func performRequest(t *testing.T, router http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, target, nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func decodeResponse(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()

	if err := json.Unmarshal(recorder.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response: %v, body=%s", err, recorder.Body.String())
	}
}
