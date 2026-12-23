package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
)

func (builder *builder) withTransaction(ctx context.Context, operation func(transaction *sql.Tx) error) error {
	transaction, err := builder.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[musicbrainzloader:withTransaction] begin transaction: %w", err)
	}

	if err := operation(transaction); err != nil {
		_ = transaction.Rollback()
		return err
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("[musicbrainzloader:withTransaction] commit transaction: %w", err)
	}

	return nil
}

func forEachRow(
	ctx context.Context,
	reader io.Reader,
	expectedFields int,
	handle func(row *copyRow) error,
) error {
	copyReader := newCopyReader(reader)

	for {
		row, err := copyReader.next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("[musicbrainzloader:forEachRow] read row %d: %w", copyReader.rowNumber+1, err)
		}
		if row.fieldCount() != expectedFields {
			return fmt.Errorf(
				"[musicbrainzloader:forEachRow] row %d: got %d fields, want %d",
				row.number,
				row.fieldCount(),
				expectedFields,
			)
		}
		if err := handle(row); err != nil {
			return fmt.Errorf("[musicbrainzloader:forEachRow] row %d: %w", row.number, err)
		}
		if copyReader.rowNumber%4096 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}
}

func logTableLoaded(ctx context.Context, caller string, tableName string) {
	slog.InfoContext(
		ctx,
		"loaded table",
		slog.String("caller", caller),
		slog.String("table", tableName),
	)
}
