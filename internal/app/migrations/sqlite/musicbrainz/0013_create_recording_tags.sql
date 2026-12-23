CREATE TABLE recording_tags (
    recording_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (recording_id, tag_id)
) WITHOUT ROWID;
