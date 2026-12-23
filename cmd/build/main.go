// Command build converts MusicBrainz dump archives into a read-only SQLite database.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"kumabrainz/internal/app/migrations"
	"kumabrainz/internal/core/db/migrate"
	"kumabrainz/internal/core/db/sqlite"
	"kumabrainz/internal/core/musicbrainzloader"
)

// main rebuilds the MusicBrainz SQLite database from the dump archives.
//
// Usage:
//
//	go run ./cmd/build \
//	    -core ./mbdump.tar.bz2 \
//	    -derived ./mbdump-derived.tar.bz2 \
//	    -out ./dist/kumabrainz.db
func main() {
	coreArchivePath := flag.String("core", "mbdump.tar.bz2", "path to the MusicBrainz core dump")
	derivedArchivePath := flag.String("derived", "mbdump-derived.tar.bz2", "path to the MusicBrainz derived dump")
	outputPath := flag.String("out", "dist/kumabrainz.db", "path to the generated SQLite database")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *coreArchivePath, *derivedArchivePath, *outputPath); err != nil {
		slog.Error("[build:main] database build failed", slog.String("caller", "build:main"), slog.Any("err", err))
		os.Exit(1)
	}

	slog.Info("database built", slog.String("caller", "build:main"), slog.String("path", *outputPath))
}

func run(ctx context.Context, coreArchivePath string, derivedArchivePath string, outputPath string) error {
	if coreArchivePath == "" {
		return fmt.Errorf("[build:run] core archive path is required")
	}
	if derivedArchivePath == "" {
		return fmt.Errorf("[build:run] derived archive path is required")
	}
	if outputPath == "" {
		return fmt.Errorf("[build:run] output path is required")
	}

	outputDirectory := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDirectory, 0o755); err != nil {
		return fmt.Errorf("[build:run] create output directory: %w", err)
	}

	temporaryFile, err := os.CreateTemp(outputDirectory, "."+filepath.Base(outputPath)+".tmp-*")
	if err != nil {
		return fmt.Errorf("[build:run] create temporary file: %w", err)
	}
	temporaryPath := temporaryFile.Name()
	if err := temporaryFile.Close(); err != nil {
		_ = os.Remove(temporaryPath)
		return fmt.Errorf("[build:run] close temporary file: %w", err)
	}
	if err := os.Remove(temporaryPath); err != nil {
		return fmt.Errorf("[build:run] remove temporary placeholder: %w", err)
	}

	completed := false
	defer func() {
		if !completed {
			removeDatabaseFiles(temporaryPath)
		}
	}()

	if err := buildDatabase(ctx, temporaryPath, coreArchivePath, derivedArchivePath); err != nil {
		return err
	}
	if err := syncFile(temporaryPath); err != nil {
		return fmt.Errorf("[build:run] sync generated database: %w", err)
	}
	if err := os.Rename(temporaryPath, outputPath); err != nil {
		return fmt.Errorf("[build:run] move generated database into place: %w", err)
	}

	completed = true
	return nil
}

func buildDatabase(
	ctx context.Context,
	databasePath string,
	coreArchivePath string,
	derivedArchivePath string,
) (returnedError error) {
	database, err := sqlite.OpenWithWrite(databasePath)
	if err != nil {
		return fmt.Errorf("[build:buildDatabase] open database: %w", err)
	}
	defer func() {
		if closeErr := database.Close(); closeErr != nil && returnedError == nil {
			returnedError = fmt.Errorf("[build:buildDatabase] close database: %w", closeErr)
		}
	}()

	if err = migrate.Apply(ctx, database, sqlite.Dialect{}, migrations.MusicBrainzSource()); err != nil {
		return fmt.Errorf("[build:buildDatabase] apply migrations: %w", err)
	}

	if err := musicbrainzloader.Load(ctx, database, musicbrainzloader.LoadOptions{
		CoreArchivePath:    coreArchivePath,
		DerivedArchivePath: derivedArchivePath,
	}); err != nil {
		return fmt.Errorf("[build:buildDatabase] load dumps: %w", err)
	}

	return nil
}

func removeDatabaseFiles(databasePath string) {
	for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
		_ = os.Remove(databasePath + suffix)
	}
}

func syncFile(filePath string) error {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	return file.Sync()
}
