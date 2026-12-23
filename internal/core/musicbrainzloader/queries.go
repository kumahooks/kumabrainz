package musicbrainzloader

import (
	"embed"
	"fmt"
)

//go:embed queries/*.sql
var queryFiles embed.FS

var (
	optimizeRecordingSearchQuery = mustReadQuery("optimize_recording_search.sql")
	analyzeQuery                 = mustReadQuery("analyze.sql")
	checkDatabaseEmptyQuery      = mustReadQuery("check_database_empty.sql")

	insertArtistQuery            = mustReadQuery("insert_artist.sql")
	insertArtistCreditEntryQuery = mustReadQuery("insert_artist_credit_entry.sql")
	insertLabelQuery             = mustReadQuery("insert_label.sql")
	insertReleaseStatusQuery     = mustReadQuery("insert_release_status.sql")
	insertReleaseQuery           = mustReadQuery("insert_release.sql")
	insertMediumQuery            = mustReadQuery("insert_medium.sql")

	createReleaseLabelStagingQuery = mustReadQuery("create_release_label_staging.sql")
	insertReleaseLabelStagingQuery = mustReadQuery("insert_release_label_staging.sql")
	insertReleaseLabelsQuery       = mustReadQuery("insert_release_labels.sql")
	dropReleaseLabelStagingQuery   = mustReadQuery("drop_release_label_staging.sql")

	createStagedTracksQuery                      = mustReadQuery("create_staged_tracks.sql")
	insertStagedTrackQuery                       = mustReadQuery("insert_staged_track.sql")
	dropStagedTracksQuery                        = mustReadQuery("drop_staged_tracks.sql")
	findUnknownStagedTrackMediumQuery            = mustReadQuery("find_unknown_staged_track_medium.sql")
	createMediaIDIndexQuery                      = mustReadQuery("create_media_id_index.sql")
	dropMediaIDIndexQuery                        = mustReadQuery("drop_media_id_index.sql")
	insertRecordingReleasesFromStagedTracksQuery = mustReadQuery("insert_recording_releases_from_staged_tracks.sql")
	insertTracksFromStagedTracksQuery            = mustReadQuery("insert_tracks_from_staged_tracks.sql")

	createStagedReleaseDatesQuery = mustReadQuery("create_staged_release_dates.sql")
	insertStagedReleaseDateQuery  = mustReadQuery("insert_staged_release_date.sql")
	applyStagedReleaseDatesQuery  = mustReadQuery("apply_staged_release_dates.sql")
	dropStagedReleaseDatesQuery   = mustReadQuery("drop_staged_release_dates.sql")

	insertRecordingQuery    = mustReadQuery("insert_recording.sql")
	insertRecordingTagQuery = mustReadQuery("insert_recording_tag.sql")
	insertReleaseTagQuery   = mustReadQuery("insert_release_tag.sql")
	insertTagQuery          = mustReadQuery("insert_tag.sql")
	insertMetadataQuery     = mustReadQuery("insert_metadata.sql")

	selectRecordingSearchBatchQuery = mustReadQuery("select_recording_search_batch.sql")
	selectArtistSearchTextQuery     = mustReadQuery("select_artist_search_text.sql")
	selectReleaseSearchTextQuery    = mustReadQuery("select_release_search_text.sql")
	insertRecordingSearchQuery      = mustReadQuery("insert_recording_search.sql")
)

func mustReadQuery(name string) string {
	queryBytes, err := queryFiles.ReadFile("queries/" + name)
	if err != nil {
		panic(fmt.Sprintf("[musicbrainzloader:mustReadQuery] read %s: %v", name, err))
	}

	return string(queryBytes)
}
