CREATE TABLE IF NOT EXISTS schema_migrations (
    sequence INTEGER NOT NULL PRIMARY KEY,
    filename TEXT NOT NULL,
    checksum_sha256 TEXT NOT NULL,
    applied_at_unix INTEGER NOT NULL
)
