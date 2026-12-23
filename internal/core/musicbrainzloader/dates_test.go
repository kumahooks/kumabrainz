package musicbrainzloader

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"kumabrainz/internal/core/db/sqlite"
)

func TestDateFromRowValidatesParts(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid", input: "2020\t12\t31"},
		{name: "nulls", input: `\N	\N	\N`},
		{name: "year high", input: "32768\t01\t01", wantErr: true},
		{name: "year low", input: "-32769\t01\t01", wantErr: true},
		{name: "month zero", input: "2020\t00\t01", wantErr: true},
		{name: "month high", input: "2020\t13\t01", wantErr: true},
		{name: "day zero", input: "2020\t01\t00", wantErr: true},
		{name: "day high", input: "2020\t01\t32", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := newCopyReader(strings.NewReader(test.input))
			row, err := reader.next()
			if err != nil {
				t.Fatalf("next: %v", err)
			}

			_, _, _, err = dateFromRow(row, 0)
			if test.wantErr {
				if err == nil {
					t.Fatal("dateFromRow: got nil error, want failure")
				}
				return
			}
			if err != nil {
				t.Fatalf("dateFromRow: %v", err)
			}
		})
	}
}

func TestApplyStagedReleaseDatesSelectsEarliestWithNullsLast(t *testing.T) {
	database, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()

	for _, statement := range []string{
		`CREATE TABLE releases (
			id INTEGER PRIMARY KEY,
			date_year INTEGER,
			date_month INTEGER,
			date_day INTEGER
		)`,
		`CREATE TABLE staged_release_dates (
			release_id INTEGER NOT NULL,
			date_year INTEGER,
			date_month INTEGER,
			date_day INTEGER
		)`,
		`INSERT INTO releases (id) VALUES (1), (2), (3), (4)`,
	} {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}

	rows := []struct {
		releaseID int64
		year      any
		month     any
		day       any
	}{
		{releaseID: 1, year: 2020, month: nil, day: nil},
		{releaseID: 1, year: 2020, month: 5, day: 3},
		{releaseID: 2, year: nil, month: nil, day: nil},
		{releaseID: 3, year: nil, month: 2, day: nil},
		{releaseID: 3, year: 2021, month: 1, day: 1},
	}
	for _, row := range rows {
		if _, err := database.Exec(
			insertStagedReleaseDateQuery,
			row.releaseID,
			row.year,
			row.month,
			row.day,
		); err != nil {
			t.Fatalf("insert staged date: %v", err)
		}
	}

	if _, err := database.ExecContext(context.Background(), applyStagedReleaseDatesQuery); err != nil {
		t.Fatalf("apply staged dates: %v", err)
	}

	tests := []struct {
		releaseID int64
		year      sql.NullInt64
		month     sql.NullInt64
		day       sql.NullInt64
	}{
		{
			releaseID: 1,
			year:      sql.NullInt64{Int64: 2020, Valid: true},
			month:     sql.NullInt64{Int64: 5, Valid: true},
			day:       sql.NullInt64{Int64: 3, Valid: true},
		},
		{releaseID: 2},
		{
			releaseID: 3,
			year:      sql.NullInt64{Int64: 2021, Valid: true},
			month:     sql.NullInt64{Int64: 1, Valid: true},
			day:       sql.NullInt64{Int64: 1, Valid: true},
		},
		{releaseID: 4},
	}
	for _, test := range tests {
		var year, month, day sql.NullInt64
		if err := database.QueryRow(
			`SELECT date_year, date_month, date_day FROM releases WHERE id = ?`,
			test.releaseID,
		).Scan(&year, &month, &day); err != nil {
			t.Fatalf("select release %d: %v", test.releaseID, err)
		}
		if year != test.year || month != test.month || day != test.day {
			t.Errorf(
				"release %d date: got (%v, %v, %v), want (%v, %v, %v)",
				test.releaseID,
				year,
				month,
				day,
				test.year,
				test.month,
				test.day,
			)
		}
	}
}
