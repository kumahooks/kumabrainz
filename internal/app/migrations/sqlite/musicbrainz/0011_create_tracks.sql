CREATE TABLE tracks (
    medium_id INTEGER NOT NULL,
    position INTEGER NOT NULL,
    id INTEGER NOT NULL,
    musicbrainz_id TEXT NOT NULL,
    number TEXT NOT NULL,
    title TEXT NOT NULL,
    recording_id INTEGER NOT NULL,
    PRIMARY KEY (medium_id, position, id)
) WITHOUT ROWID;
