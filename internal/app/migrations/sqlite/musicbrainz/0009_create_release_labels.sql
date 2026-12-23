CREATE TABLE release_labels (
    release_id INTEGER NOT NULL,
    position INTEGER NOT NULL,
    label_id INTEGER,
    PRIMARY KEY (release_id, position)
) WITHOUT ROWID;
