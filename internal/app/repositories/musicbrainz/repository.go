// Package musicbrainzrepository provides read-only SQL access to the MusicBrainz database.
package musicbrainzrepository

import (
	"context"
	"database/sql"
	"embed"

	"kumabrainz/internal/app/repositories"
	"kumabrainz/internal/core/db/driver"
)

//go:embed queries/*.sql
var queryFiles embed.FS

var (
	searchRecordingsQuery             = repositories.MustReadQuery(queryFiles, "queries/search_recordings.sql")
	findRecordingByMusicBrainzIDQuery = repositories.MustReadQuery(
		queryFiles,
		"queries/find_recording_by_musicbrainz_id.sql",
	)
	listArtistCreditEntriesQuery  = repositories.MustReadQuery(queryFiles, "queries/list_artist_credit_entries.sql")
	listReleasesForRecordingQuery = repositories.MustReadQuery(
		queryFiles,
		"queries/list_releases_for_recording.sql",
	)
	findReleaseByMusicBrainzIDQuery = repositories.MustReadQuery(
		queryFiles,
		"queries/find_release_by_musicbrainz_id.sql",
	)
	listReleaseLabelsQuery = repositories.MustReadQuery(queryFiles, "queries/list_release_labels.sql")
	listReleaseMediaQuery  = repositories.MustReadQuery(queryFiles, "queries/list_release_media.sql")
	listReleaseTracksQuery = repositories.MustReadQuery(queryFiles, "queries/list_release_tracks.sql")
	listRecordingTagsQuery = repositories.MustReadQuery(queryFiles, "queries/list_recording_tags.sql")
	listReleaseTagsQuery   = repositories.MustReadQuery(queryFiles, "queries/list_release_tags.sql")
)

type SearchRecordingRecord struct {
	ID             int64
	MusicBrainzID  string
	Title          string
	ArtistCreditID int64
	BM25Score      float64
}

type RecordingRecord struct {
	ID             int64
	MusicBrainzID  string
	Title          string
	ArtistCreditID int64
}

type ArtistCreditEntryRecord struct {
	ArtistMusicBrainzID string
	ArtistName          string
	CreditedName        string
	JoinPhrase          string
}

type ReleaseStubRecord struct {
	MusicBrainzID string
	Title         string
	Status        sql.NullString
	DateYear      sql.NullInt64
	DateMonth     sql.NullInt64
	DateDay       sql.NullInt64
}

type ReleaseRecord struct {
	ID             int64
	MusicBrainzID  string
	Title          string
	ArtistCreditID int64
	DateYear       sql.NullInt64
	DateMonth      sql.NullInt64
	DateDay        sql.NullInt64
}

type ReleaseLabelRecord struct {
	LabelMusicBrainzID sql.NullString
	LabelName          sql.NullString
}

type MediaRecord struct {
	ID       int64
	Position int
}

type TrackRecord struct {
	MediumID               int64
	MusicBrainzID          string
	Position               int
	Number                 string
	Title                  string
	RecordingMusicBrainzID string
}

type TagRecord struct {
	Name    string
	IsGenre bool
}

// Repository defines read access to recordings and releases.
type Repository interface {
	SearchRecordings(ctx context.Context, ftsQuery string, limit int) ([]SearchRecordingRecord, error)
	FindRecordingByMusicBrainzID(ctx context.Context, musicbrainzID string) (RecordingRecord, error)
	ListArtistCreditEntries(ctx context.Context, artistCreditID int64) ([]ArtistCreditEntryRecord, error)
	ListReleasesForRecording(ctx context.Context, recordingID int64) ([]ReleaseStubRecord, error)
	ListRecordingTags(ctx context.Context, recordingID int64) ([]TagRecord, error)
	FindReleaseByMusicBrainzID(ctx context.Context, musicbrainzID string) (ReleaseRecord, error)
	ListReleaseLabels(ctx context.Context, releaseID int64) ([]ReleaseLabelRecord, error)
	ListReleaseMedia(ctx context.Context, releaseID int64) ([]MediaRecord, error)
	ListReleaseTracks(ctx context.Context, releaseID int64) ([]TrackRecord, error)
	ListReleaseTags(ctx context.Context, releaseID int64) ([]TagRecord, error)
}

// SQLRepository is the SQL-backed implementation of Repository.
type SQLRepository struct {
	databaseConnection driver.DBTX
}

// NewRepository creates a new SQLRepository backed by the given connection.
func NewRepository(databaseConnection driver.DBTX) *SQLRepository {
	return &SQLRepository{databaseConnection: databaseConnection}
}

var _ Repository = (*SQLRepository)(nil)

func (repository *SQLRepository) SearchRecordings(
	ctx context.Context,
	ftsQuery string,
	limit int,
) ([]SearchRecordingRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, searchRecordingsQuery, ftsQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recordingRecords []SearchRecordingRecord
	for rows.Next() {
		var recordingRecord SearchRecordingRecord
		if err := rows.Scan(
			&recordingRecord.ID,
			&recordingRecord.MusicBrainzID,
			&recordingRecord.Title,
			&recordingRecord.ArtistCreditID,
			&recordingRecord.BM25Score,
		); err != nil {
			return nil, err
		}

		recordingRecords = append(recordingRecords, recordingRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return recordingRecords, nil
}

func (repository *SQLRepository) FindRecordingByMusicBrainzID(
	ctx context.Context,
	musicbrainzID string,
) (RecordingRecord, error) {
	row := repository.databaseConnection.QueryRowContext(ctx, findRecordingByMusicBrainzIDQuery, musicbrainzID)

	var recordingRecord RecordingRecord
	if err := row.Scan(
		&recordingRecord.ID,
		&recordingRecord.MusicBrainzID,
		&recordingRecord.Title,
		&recordingRecord.ArtistCreditID,
	); err != nil {
		return RecordingRecord{}, err
	}

	return recordingRecord, nil
}

func (repository *SQLRepository) ListArtistCreditEntries(
	ctx context.Context,
	artistCreditID int64,
) ([]ArtistCreditEntryRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, listArtistCreditEntriesQuery, artistCreditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entryRecords []ArtistCreditEntryRecord
	for rows.Next() {
		var entryRecord ArtistCreditEntryRecord
		if err := rows.Scan(
			&entryRecord.ArtistMusicBrainzID,
			&entryRecord.ArtistName,
			&entryRecord.CreditedName,
			&entryRecord.JoinPhrase,
		); err != nil {
			return nil, err
		}

		entryRecords = append(entryRecords, entryRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return entryRecords, nil
}

func (repository *SQLRepository) ListReleasesForRecording(
	ctx context.Context,
	recordingID int64,
) ([]ReleaseStubRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, listReleasesForRecordingQuery, recordingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var releaseRecords []ReleaseStubRecord
	for rows.Next() {
		var releaseRecord ReleaseStubRecord
		if err := rows.Scan(
			&releaseRecord.MusicBrainzID,
			&releaseRecord.Title,
			&releaseRecord.Status,
			&releaseRecord.DateYear,
			&releaseRecord.DateMonth,
			&releaseRecord.DateDay,
		); err != nil {
			return nil, err
		}

		releaseRecords = append(releaseRecords, releaseRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return releaseRecords, nil
}

func (repository *SQLRepository) ListRecordingTags(
	ctx context.Context,
	recordingID int64,
) ([]TagRecord, error) {
	return repository.listTags(ctx, listRecordingTagsQuery, recordingID)
}

func (repository *SQLRepository) FindReleaseByMusicBrainzID(
	ctx context.Context,
	musicbrainzID string,
) (ReleaseRecord, error) {
	row := repository.databaseConnection.QueryRowContext(ctx, findReleaseByMusicBrainzIDQuery, musicbrainzID)

	var releaseRecord ReleaseRecord
	if err := row.Scan(
		&releaseRecord.ID,
		&releaseRecord.MusicBrainzID,
		&releaseRecord.Title,
		&releaseRecord.ArtistCreditID,
		&releaseRecord.DateYear,
		&releaseRecord.DateMonth,
		&releaseRecord.DateDay,
	); err != nil {
		return ReleaseRecord{}, err
	}

	return releaseRecord, nil
}

func (repository *SQLRepository) ListReleaseLabels(
	ctx context.Context,
	releaseID int64,
) ([]ReleaseLabelRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, listReleaseLabelsQuery, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var labelRecords []ReleaseLabelRecord
	for rows.Next() {
		var labelRecord ReleaseLabelRecord
		if err := rows.Scan(&labelRecord.LabelMusicBrainzID, &labelRecord.LabelName); err != nil {
			return nil, err
		}

		labelRecords = append(labelRecords, labelRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return labelRecords, nil
}

func (repository *SQLRepository) ListReleaseMedia(
	ctx context.Context,
	releaseID int64,
) ([]MediaRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, listReleaseMediaQuery, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mediaRecords []MediaRecord
	for rows.Next() {
		var mediaRecord MediaRecord
		if err := rows.Scan(&mediaRecord.ID, &mediaRecord.Position); err != nil {
			return nil, err
		}

		mediaRecords = append(mediaRecords, mediaRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return mediaRecords, nil
}

func (repository *SQLRepository) ListReleaseTracks(
	ctx context.Context,
	releaseID int64,
) ([]TrackRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, listReleaseTracksQuery, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trackRecords []TrackRecord
	for rows.Next() {
		var trackRecord TrackRecord
		if err := rows.Scan(
			&trackRecord.MediumID,
			&trackRecord.MusicBrainzID,
			&trackRecord.Position,
			&trackRecord.Number,
			&trackRecord.Title,
			&trackRecord.RecordingMusicBrainzID,
		); err != nil {
			return nil, err
		}

		trackRecords = append(trackRecords, trackRecord)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trackRecords, nil
}

func (repository *SQLRepository) ListReleaseTags(
	ctx context.Context,
	releaseID int64,
) ([]TagRecord, error) {
	return repository.listTags(ctx, listReleaseTagsQuery, releaseID)
}

func (repository *SQLRepository) listTags(
	ctx context.Context,
	query string,
	entityID int64,
) ([]TagRecord, error) {
	rows, err := repository.databaseConnection.QueryContext(ctx, query, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tagRecords []TagRecord
	for rows.Next() {
		var name string
		var isGenre int64
		if err := rows.Scan(&name, &isGenre); err != nil {
			return nil, err
		}

		tagRecords = append(tagRecords, TagRecord{Name: name, IsGenre: isGenre != 0})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tagRecords, nil
}
