CREATE TABLE recording_releases (
    recording_id INTEGER NOT NULL,
    release_id INTEGER NOT NULL,
    PRIMARY KEY (recording_id, release_id)
) WITHOUT ROWID;
