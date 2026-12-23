CREATE TABLE release_tags (
    release_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (release_id, tag_id)
) WITHOUT ROWID;
