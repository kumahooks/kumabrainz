// Package sqlite manages SQLite database connections.
package sqlite

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const DriverName = "sqlite"

// Open opens or creates a writable SQLite database at path and applies connection pragmas.
func Open(path string) (*sql.DB, error) {
	return open(path, "sqlite:Open", []string{
		"journal_mode(WAL)",
		"synchronous(NORMAL)",
		"foreign_keys(ON)",
		"busy_timeout(5000)",
	})
}

// OpenReadOnly opens an existing SQLite database read-only.
func OpenReadOnly(path string) (*sql.DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("[sqlite:OpenReadOnly] path is required")
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("[sqlite:OpenReadOnly] resolve path: %w", err)
	}

	// SQLite file URIs require forward slashes and a leading slash before a Windows drive letter.
	uriPath := filepath.ToSlash(absolutePath)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}

	databaseURL := url.URL{Scheme: "file", Path: uriPath}
	queryValues := databaseURL.Query()
	queryValues.Set("mode", "ro")
	queryValues.Set("immutable", "1")
	queryValues.Set("_query_only", "1")
	queryValues.Set("_busy_timeout", "5000")
	databaseURL.RawQuery = queryValues.Encode()

	database, err := sql.Open(DriverName, databaseURL.String())
	if err != nil {
		return nil, fmt.Errorf("[sqlite:OpenReadOnly] open: %w", err)
	}

	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("[sqlite:OpenReadOnly] ping: %w", err)
	}

	slog.Info(
		"opened database read-only",
		slog.String("caller", "sqlite:OpenReadOnly"),
		slog.String("path", path),
	)

	return database, nil
}

// OpenWithWrite opens a fresh SQLite database configured for bulk construction.
func OpenWithWrite(path string) (*sql.DB, error) {
	database, err := open(path, "sqlite:OpenWithWrite", []string{
		"journal_mode(OFF)",
		"synchronous(OFF)",
		"temp_store(FILE)",
		"locking_mode(EXCLUSIVE)",
		"foreign_keys(OFF)",
		"cache_size(-131072)",
	})
	if err != nil {
		return nil, err
	}

	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)

	return database, nil
}

func open(path string, caller string, pragmas []string) (*sql.DB, error) {
	dsnOptions, err := dsnOptionsWithPragmas(path, pragmas)
	if err != nil {
		return nil, err
	}

	database, err := sql.Open(DriverName, dsnOptions)
	if err != nil {
		return nil, fmt.Errorf("[%s] open: %w", caller, err)
	}

	// SQLite :memory: creates one isolated DB per connection. Keep a single pooled connection so schema/data remain
	// consistent in tests.
	if path == ":memory:" || strings.HasPrefix(path, "file::memory:") {
		database.SetMaxOpenConns(1)
		database.SetMaxIdleConns(1)
	}

	slog.Info(
		"opened database",
		slog.String("caller", caller),
		slog.String("path", path),
	)
	slog.Debug(
		"configured via DSN pragmas",
		slog.String("caller", caller),
		slog.String("path", path),
	)

	return database, nil
}

// dsnOptionsWithPragmas injects per-connection PRAGMA settings via modernc DSN params.
//
// ref: https://sqlite.org/wal.html
// ref: https://sqlite.org/pragma.html#pragma_synchronous
// ref: https://sqlite.org/foreignkeys.html
// ref: https://sqlite.org/c3ref/busy_handler.html
func dsnOptionsWithPragmas(path string, pragmas []string) (string, error) {
	basePath := path
	rawQuery := ""
	if before, after, hasQuery := strings.Cut(path, "?"); hasQuery {
		basePath = before
		rawQuery = after
	}

	queryValues, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", fmt.Errorf("[sqlite:dsnOptionsWithPragmas] parse dsn query: %w", err)
	}

	for _, pragma := range pragmas {
		queryValues.Add("_pragma", pragma)
	}

	return basePath + "?" + queryValues.Encode(), nil
}
