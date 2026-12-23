CREATE TABLE recordings (
    id INTEGER PRIMARY KEY,
    musicbrainz_id TEXT NOT NULL,
    title TEXT NOT NULL,
    artist_credit_id INTEGER NOT NULL
);

CREATE UNIQUE INDEX recordings_musicbrainz_id_idx ON recordings (musicbrainz_id);
