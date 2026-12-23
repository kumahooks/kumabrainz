package musicbrainzloader

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	minSourceSmallInt int64 = -32768
	maxSourceSmallInt int64 = 32767
)

func (builder *builder) applyReleaseDates(ctx context.Context) error {
	err := builder.withTransaction(ctx, func(transaction *sql.Tx) error {
		if _, err := transaction.ExecContext(ctx, applyStagedReleaseDatesQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:applyReleaseDates] update releases: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, dropStagedReleaseDatesQuery); err != nil {
			return fmt.Errorf("[musicbrainzloader:applyReleaseDates] drop staging table: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	logTableLoaded(ctx, "musicbrainzloader:applyReleaseDates", "release_dates")
	return nil
}

func dateFromRow(row *copyRow, yearIndex int) (sql.NullInt64, sql.NullInt64, sql.NullInt64, error) {
	year, err := validatedDatePart(row, yearIndex, minSourceSmallInt, maxSourceSmallInt)
	if err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, err
	}

	month, err := validatedDatePart(row, yearIndex+1, 1, 12)
	if err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, err
	}

	day, err := validatedDatePart(row, yearIndex+2, 1, 31)
	if err != nil {
		return sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, err
	}

	return year, month, day, nil
}

func validatedDatePart(row *copyRow, index int, minimum int64, maximum int64) (sql.NullInt64, error) {
	value, valid, err := row.nullableInteger(index)
	if err != nil {
		return sql.NullInt64{}, err
	}
	if !valid {
		return sql.NullInt64{}, nil
	}
	if value < minimum || value > maximum {
		return sql.NullInt64{}, fmt.Errorf(
			"[musicbrainzloader:validatedDatePart] field %d value %d outside %d..%d",
			index,
			value,
			minimum,
			maximum,
		)
	}

	return sql.NullInt64{Int64: value, Valid: true}, nil
}
