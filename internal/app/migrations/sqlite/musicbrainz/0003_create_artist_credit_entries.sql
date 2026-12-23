CREATE TABLE artist_credit_entries (
    artist_credit_id INTEGER NOT NULL,
    position INTEGER NOT NULL,
    artist_id INTEGER NOT NULL,
    credited_name TEXT NOT NULL,
    join_phrase TEXT NOT NULL,
    PRIMARY KEY (artist_credit_id, position)
) WITHOUT ROWID;
