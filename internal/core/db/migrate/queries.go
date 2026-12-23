package migrate

import (
	"context"
	"embed"
	"fmt"

	"kumabrainz/internal/core/db/driver"
)

//go:embed queries/*.sql
var queryFiles embed.FS

var (
	latestSequenceQuery          = mustReadQuery("latest_sequence.sql")
	trackingTableExistsQuery     = mustReadQuery("tracking_table_exists.sql")
	createTrackingTableQuery     = mustReadQuery("create_tracking_table.sql")
	selectAppliedMigrationsQuery = mustReadQuery("select_applied_migrations.sql")
	insertAppliedMigrationQuery  = mustReadQuery("insert_applied_migration.sql")
)

func mustReadQuery(name string) string {
	queryBytes, err := queryFiles.ReadFile("queries/" + name)
	if err != nil {
		panic(fmt.Sprintf("[migrate:mustReadQuery] read %s: %v", name, err))
	}

	return string(queryBytes)
}

// LatestSequence returns the highest applied migration sequence, or zero when no migrations have been applied.
func LatestSequence(ctx context.Context, databaseConnection driver.DBTX) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	tableExists, err := trackingTableExists(ctx, databaseConnection)
	if err != nil {
		return 0, err
	}
	if !tableExists {
		return 0, nil
	}

	var sequence int64
	if err := databaseConnection.QueryRowContext(ctx, latestSequenceQuery).Scan(&sequence); err != nil {
		return 0, fmt.Errorf("[migrate:LatestSequence] query schema version: %w", err)
	}

	return sequence, nil
}
