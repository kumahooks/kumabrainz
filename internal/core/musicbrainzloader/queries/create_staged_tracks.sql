CREATE TABLE staged_tracks (
    id INTEGER NOT NULL,
    musicbrainz_id TEXT NOT NULL,
    medium_id INTEGER NOT NULL,
    position INTEGER NOT NULL,
    number TEXT NOT NULL,
    title TEXT NOT NULL,
    recording_id INTEGER NOT NULL,
    is_data_track INTEGER NOT NULL
)
