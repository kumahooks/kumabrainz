CREATE TABLE releases (
    id INTEGER PRIMARY KEY,
    musicbrainz_id TEXT NOT NULL,
    title TEXT NOT NULL,
    artist_credit_id INTEGER NOT NULL,
    status_id INTEGER,
    date_year INTEGER,
    date_month INTEGER,
    date_day INTEGER
);

CREATE UNIQUE INDEX releases_musicbrainz_id_idx ON releases (musicbrainz_id);
