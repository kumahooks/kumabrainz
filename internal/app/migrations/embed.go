// Package migrations embeds SQL migration files for the application.
package migrations

import "embed"

//go:embed sqlite/musicbrainz/*.sql
var Files embed.FS
