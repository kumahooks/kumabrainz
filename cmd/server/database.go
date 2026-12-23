package main

import (
	"database/sql"
	"fmt"

	"kumabrainz/internal/core/config"
	"kumabrainz/internal/core/db"
	"kumabrainz/internal/core/db/dialect"
)

func openAppDatabase(configuration *config.Config) (*sql.DB, dialect.Dialect, error) {
	databaseConnection, databaseDialect, err := db.OpenReadOnly(
		configuration.Server.DB.Driver,
		configuration.Server.DB.Path,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("[server:openAppDatabase] open database: %w", err)
	}

	return databaseConnection, databaseDialect, nil
}
