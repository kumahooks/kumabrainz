CREATE TABLE media (
    release_id INTEGER NOT NULL,
    position INTEGER NOT NULL,
    id INTEGER NOT NULL,
    PRIMARY KEY (release_id, position, id)
) WITHOUT ROWID;
