// Package musicbrainzservice handles MusicBrainz API response assembly and search query mapping.
package musicbrainzservice

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	musicbrainzrepository "kumabrainz/internal/app/repositories/musicbrainz"
)

const (
	DefaultSearchLimit = 25
	MaximumSearchLimit = 100
)

var (
	ErrInvalidQuery      = errors.New("invalid search query")
	ErrRecordingNotFound = errors.New("recording not found")
	ErrReleaseNotFound   = errors.New("release not found")
)

var searchColumnByField = map[string]string{
	"recording": "title",
	"artist":    "artist",
	"release":   "release",
}

type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ArtistCredit struct {
	Name       string `json:"name"`
	JoinPhrase string `json:"joinphrase"`
	Artist     Artist `json:"artist"`
}

type ReleaseStub struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

type Tag struct {
	Name string `json:"name"`
}

type Label struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type LabelInfo struct {
	Label *Label `json:"label"`
}

type RecordingReference struct {
	ID string `json:"id"`
}

type Track struct {
	ID        string             `json:"id"`
	Position  int                `json:"position"`
	Number    string             `json:"number"`
	Title     string             `json:"title"`
	Recording RecordingReference `json:"recording"`
}

type Medium struct {
	Position   int     `json:"position"`
	TrackCount int     `json:"track-count"`
	Tracks     []Track `json:"tracks"`
}

type SearchRecording struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Score        int            `json:"score"`
	ArtistCredit []ArtistCredit `json:"artist-credit"`
	Releases     []ReleaseStub  `json:"releases"`
}

type SearchResult struct {
	Recordings []SearchRecording `json:"recordings"`
}

type Recording struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	ArtistCredit []ArtistCredit `json:"artist-credit"`
	Releases     []ReleaseStub  `json:"releases"`
	Genres       []Tag          `json:"genres"`
	Tags         []Tag          `json:"tags"`
}

type Release struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Date         string         `json:"date"`
	ArtistCredit []ArtistCredit `json:"artist-credit"`
	LabelInfo    []LabelInfo    `json:"label-info"`
	Media        []Medium       `json:"media"`
	Genres       []Tag          `json:"genres"`
	Tags         []Tag          `json:"tags"`
}

// Service provides MusicBrainz lookup and search operations.
type Service struct {
	repository musicbrainzrepository.Repository
}

// NewService creates a MusicBrainz service.
func NewService(repository musicbrainzrepository.Repository) *Service {
	return &Service{repository: repository}
}

func (service *Service) SearchRecordings(ctx context.Context, rawQuery string, limit int) (SearchResult, error) {
	ftsQuery, err := buildFTSQuery(rawQuery)
	if err != nil {
		return SearchResult{}, fmt.Errorf("[musicbrainz:SearchRecordings] build query: %w", err)
	}

	if limit < 1 {
		limit = DefaultSearchLimit
	}
	if limit > MaximumSearchLimit {
		limit = MaximumSearchLimit
	}

	recordingRecords, err := service.repository.SearchRecordings(ctx, ftsQuery, limit)
	if err != nil {
		return SearchResult{}, fmt.Errorf("[musicbrainz:SearchRecordings] search recordings: %w", err)
	}

	result := SearchResult{Recordings: make([]SearchRecording, 0, len(recordingRecords))}
	if len(recordingRecords) == 0 {
		return result, nil
	}

	topConfidence := confidenceFromBM25(recordingRecords[0].BM25Score)
	for index, recordingRecord := range recordingRecords {
		artistCredits, err := service.listArtistCredits(ctx, recordingRecord.ArtistCreditID)
		if err != nil {
			return SearchResult{}, fmt.Errorf("[musicbrainz:SearchRecordings] list artist credits: %w", err)
		}

		releases, err := service.listReleasesForRecording(ctx, recordingRecord.ID)
		if err != nil {
			return SearchResult{}, fmt.Errorf("[musicbrainz:SearchRecordings] list releases: %w", err)
		}

		confidence := confidenceFromBM25(recordingRecord.BM25Score)
		result.Recordings = append(result.Recordings, SearchRecording{
			ID:           recordingRecord.MusicBrainzID,
			Title:        recordingRecord.Title,
			Score:        searchScore(confidence, topConfidence, index),
			ArtistCredit: artistCredits,
			Releases:     releases,
		})
	}

	return result, nil
}

func (service *Service) GetRecording(ctx context.Context, musicbrainzID string) (Recording, error) {
	recordingRecord, err := service.repository.FindRecordingByMusicBrainzID(ctx, musicbrainzID)
	if errors.Is(err, sql.ErrNoRows) {
		return Recording{}, ErrRecordingNotFound
	}
	if err != nil {
		return Recording{}, fmt.Errorf("[musicbrainz:GetRecording] find recording: %w", err)
	}

	artistCredits, err := service.listArtistCredits(ctx, recordingRecord.ArtistCreditID)
	if err != nil {
		return Recording{}, fmt.Errorf("[musicbrainz:GetRecording] list artist credits: %w", err)
	}

	releases, err := service.listReleasesForRecording(ctx, recordingRecord.ID)
	if err != nil {
		return Recording{}, fmt.Errorf("[musicbrainz:GetRecording] list releases: %w", err)
	}

	tagRecords, err := service.repository.ListRecordingTags(ctx, recordingRecord.ID)
	if err != nil {
		return Recording{}, fmt.Errorf("[musicbrainz:GetRecording] list tags: %w", err)
	}

	genres, tags := splitTags(tagRecords)

	return Recording{
		ID:           recordingRecord.MusicBrainzID,
		Title:        recordingRecord.Title,
		ArtistCredit: artistCredits,
		Releases:     releases,
		Genres:       genres,
		Tags:         tags,
	}, nil
}

func (service *Service) GetRelease(ctx context.Context, musicbrainzID string) (Release, error) {
	releaseRecord, err := service.repository.FindReleaseByMusicBrainzID(ctx, musicbrainzID)
	if errors.Is(err, sql.ErrNoRows) {
		return Release{}, ErrReleaseNotFound
	}
	if err != nil {
		return Release{}, fmt.Errorf("[musicbrainz:GetRelease] find release: %w", err)
	}

	artistCredits, err := service.listArtistCredits(ctx, releaseRecord.ArtistCreditID)
	if err != nil {
		return Release{}, fmt.Errorf("[musicbrainz:GetRelease] list artist credits: %w", err)
	}

	labelRecords, err := service.repository.ListReleaseLabels(ctx, releaseRecord.ID)
	if err != nil {
		return Release{}, fmt.Errorf("[musicbrainz:GetRelease] list labels: %w", err)
	}

	mediaRecords, err := service.repository.ListReleaseMedia(ctx, releaseRecord.ID)
	if err != nil {
		return Release{}, fmt.Errorf("[musicbrainz:GetRelease] list media: %w", err)
	}

	trackRecords, err := service.repository.ListReleaseTracks(ctx, releaseRecord.ID)
	if err != nil {
		return Release{}, fmt.Errorf("[musicbrainz:GetRelease] list tracks: %w", err)
	}

	tagRecords, err := service.repository.ListReleaseTags(ctx, releaseRecord.ID)
	if err != nil {
		return Release{}, fmt.Errorf("[musicbrainz:GetRelease] list tags: %w", err)
	}

	genres, tags := splitTags(tagRecords)

	return Release{
		ID:           releaseRecord.MusicBrainzID,
		Title:        releaseRecord.Title,
		Date:         formatDate(releaseRecord.DateYear, releaseRecord.DateMonth, releaseRecord.DateDay),
		ArtistCredit: artistCredits,
		LabelInfo:    mapLabelInfo(labelRecords),
		Media:        assembleMedia(mediaRecords, trackRecords),
		Genres:       genres,
		Tags:         tags,
	}, nil
}

func (service *Service) listArtistCredits(
	ctx context.Context,
	artistCreditID int64,
) ([]ArtistCredit, error) {
	entryRecords, err := service.repository.ListArtistCreditEntries(ctx, artistCreditID)
	if err != nil {
		return nil, err
	}

	artistCredits := make([]ArtistCredit, 0, len(entryRecords))
	for _, entryRecord := range entryRecords {
		artistCredits = append(artistCredits, ArtistCredit{
			Name:       entryRecord.CreditedName,
			JoinPhrase: entryRecord.JoinPhrase,
			Artist: Artist{
				ID:   entryRecord.ArtistMusicBrainzID,
				Name: entryRecord.ArtistName,
			},
		})
	}

	return artistCredits, nil
}

func (service *Service) listReleasesForRecording(
	ctx context.Context,
	recordingID int64,
) ([]ReleaseStub, error) {
	releaseRecords, err := service.repository.ListReleasesForRecording(ctx, recordingID)
	if err != nil {
		return nil, err
	}

	releases := make([]ReleaseStub, 0, len(releaseRecords))
	for _, releaseRecord := range releaseRecords {
		releases = append(releases, ReleaseStub{
			ID:     releaseRecord.MusicBrainzID,
			Title:  releaseRecord.Title,
			Date:   formatDate(releaseRecord.DateYear, releaseRecord.DateMonth, releaseRecord.DateDay),
			Status: releaseRecord.Status.String,
		})
	}

	return releases, nil
}

func mapLabelInfo(labelRecords []musicbrainzrepository.ReleaseLabelRecord) []LabelInfo {
	labelInfos := make([]LabelInfo, 0, len(labelRecords))
	for _, labelRecord := range labelRecords {
		var label *Label
		if labelRecord.LabelMusicBrainzID.Valid && labelRecord.LabelName.Valid {
			label = &Label{
				ID:   labelRecord.LabelMusicBrainzID.String,
				Name: labelRecord.LabelName.String,
			}
		}

		labelInfos = append(labelInfos, LabelInfo{Label: label})
	}

	return labelInfos
}

func assembleMedia(
	mediaRecords []musicbrainzrepository.MediaRecord,
	trackRecords []musicbrainzrepository.TrackRecord,
) []Medium {
	tracksByMedium := make(map[int64][]Track, len(mediaRecords))
	for _, trackRecord := range trackRecords {
		tracksByMedium[trackRecord.MediumID] = append(
			tracksByMedium[trackRecord.MediumID],
			Track{
				ID:       trackRecord.MusicBrainzID,
				Position: trackRecord.Position,
				Number:   trackRecord.Number,
				Title:    trackRecord.Title,
				Recording: RecordingReference{
					ID: trackRecord.RecordingMusicBrainzID,
				},
			},
		)
	}

	media := make([]Medium, 0, len(mediaRecords))
	for _, mediaRecord := range mediaRecords {
		tracks := tracksByMedium[mediaRecord.ID]
		if tracks == nil {
			tracks = make([]Track, 0)
		}

		media = append(media, Medium{
			Position:   mediaRecord.Position,
			TrackCount: len(tracks),
			Tracks:     tracks,
		})
	}

	return media
}

func splitTags(tagRecords []musicbrainzrepository.TagRecord) ([]Tag, []Tag) {
	genres := make([]Tag, 0)
	tags := make([]Tag, 0, len(tagRecords))
	for _, tagRecord := range tagRecords {
		tag := Tag{Name: tagRecord.Name}
		tags = append(tags, tag)
		if tagRecord.IsGenre {
			genres = append(genres, tag)
		}
	}

	return genres, tags
}

func formatDate(year sql.NullInt64, month sql.NullInt64, day sql.NullInt64) string {
	if !year.Valid {
		return ""
	}

	date := fmt.Sprintf("%04d", year.Int64)
	if !month.Valid {
		return date
	}

	date += fmt.Sprintf("-%02d", month.Int64)
	if !day.Valid {
		return date
	}

	return date + fmt.Sprintf("-%02d", day.Int64)
}

func confidenceFromBM25(bm25Score float64) float64 {
	return math.Max(0, -bm25Score)
}

func searchScore(confidence float64, topConfidence float64, index int) int {
	if index == 0 {
		return 100
	}
	if topConfidence <= 0 {
		return 0
	}

	score := int(math.Round(100 * confidence / topConfidence))
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}

	return score
}

type searchClause struct {
	field string
	value string
}

func buildFTSQuery(rawQuery string) (string, error) {
	clauses, err := parseSearchClauses(rawQuery)
	if err != nil {
		return "", err
	}

	parts := make([]string, len(clauses))
	for index, clause := range clauses {
		column, ok := searchColumnByField[clause.field]
		if !ok {
			return "", fmt.Errorf("%w: unsupported field %q", ErrInvalidQuery, clause.field)
		}

		parts[index] = column + `:"` + strings.ReplaceAll(clause.value, `"`, `""`) + `"`
	}

	return strings.Join(parts, " AND "), nil
}

func parseSearchClauses(rawQuery string) ([]searchClause, error) {
	query := strings.TrimSpace(rawQuery)
	if query == "" {
		return nil, fmt.Errorf("%w: missing query", ErrInvalidQuery)
	}

	var clauses []searchClause
	position := 0
	for {
		for position < len(query) && isSearchWhitespace(query[position]) {
			position++
		}
		if position >= len(query) {
			return nil, fmt.Errorf("%w: expected field", ErrInvalidQuery)
		}

		fieldStart := position
		for position < len(query) && query[position] != ':' && !isSearchWhitespace(query[position]) {
			position++
		}
		if position == fieldStart || position >= len(query) || query[position] != ':' {
			return nil, fmt.Errorf("%w: expected field:value", ErrInvalidQuery)
		}

		field := strings.ToLower(query[fieldStart:position])
		if _, ok := searchColumnByField[field]; !ok {
			return nil, fmt.Errorf("%w: unsupported field %q", ErrInvalidQuery, field)
		}

		position++
		if position >= len(query) || query[position] != '"' {
			return nil, fmt.Errorf("%w: expected quoted value", ErrInvalidQuery)
		}
		position++

		var value strings.Builder
		closed := false
		for position < len(query) {
			character := query[position]
			position++

			if character == '\\' {
				if position >= len(query) {
					return nil, fmt.Errorf("%w: unterminated escape", ErrInvalidQuery)
				}

				value.WriteByte(query[position])
				position++
				continue
			}

			if character == '"' {
				closed = true
				break
			}

			value.WriteByte(character)
		}

		if !closed {
			return nil, fmt.Errorf("%w: unterminated quoted value", ErrInvalidQuery)
		}
		if strings.TrimSpace(value.String()) == "" {
			return nil, fmt.Errorf("%w: empty value", ErrInvalidQuery)
		}

		clauses = append(clauses, searchClause{field: field, value: value.String()})

		for position < len(query) && isSearchWhitespace(query[position]) {
			position++
		}
		if position >= len(query) {
			break
		}

		if position+3 > len(query) || !strings.EqualFold(query[position:position+3], "AND") {
			return nil, fmt.Errorf("%w: expected AND", ErrInvalidQuery)
		}
		position += 3
		if position < len(query) && !isSearchWhitespace(query[position]) {
			return nil, fmt.Errorf("%w: expected AND", ErrInvalidQuery)
		}
		for position < len(query) && isSearchWhitespace(query[position]) {
			position++
		}
		if position >= len(query) {
			return nil, fmt.Errorf("%w: expected field after AND", ErrInvalidQuery)
		}
	}

	return clauses, nil
}

func isSearchWhitespace(character byte) bool {
	return character == ' ' || character == '\t' || character == '\n' || character == '\r'
}
