// Package db manages the SQLite database connection.
package db

import (
	"database/sql"
	"fmt"

	"kumabrainz/internal/core/db/dialect"
	"kumabrainz/internal/core/db/sqlite"
)

func Open(driverName string, path string) (*sql.DB, dialect.Dialect, error) {
	if driverName != sqlite.DriverName {
		return nil, nil, fmt.Errorf("[db:Open] unsupported driver %q", driverName)
	}

	database, err := sqlite.Open(path)
	if err != nil {
		return nil, nil, err
	}

	return database, sqlite.Dialect{}, nil
}

func OpenReadOnly(driverName string, path string) (*sql.DB, dialect.Dialect, error) {
	if driverName != sqlite.DriverName {
		return nil, nil, fmt.Errorf("[db:OpenReadOnly] unsupported driver %q", driverName)
	}

	database, err := sqlite.OpenReadOnly(path)
	if err != nil {
		return nil, nil, err
	}

	return database, sqlite.Dialect{}, nil
}
