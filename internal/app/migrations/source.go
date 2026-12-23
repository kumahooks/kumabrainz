package migrations

import (
	"kumabrainz/internal/core/db/migrate"
	"kumabrainz/internal/core/db/sqlite"
)

// MusicBrainzSource returns the migration source for the generated MusicBrainz database.
func MusicBrainzSource() migrate.Source {
	return migrate.Source{
		Backend:    sqlite.DriverName,
		FileSystem: Files,
		Directory:  "sqlite/musicbrainz",
	}
}
