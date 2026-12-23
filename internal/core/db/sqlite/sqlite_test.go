package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"kumabrainz/internal/core/db/driver"
)

func TestOpen_Succeeds(t *testing.T) {
	database, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	database.Close()
}

func TestOpen_FileDatabase_UsesWALMode(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	var journalMode string
	if err := database.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}

	if journalMode != "wal" {
		t.Errorf("journal_mode: got %q, want %q", journalMode, "wal")
	}
}

func TestOpen_ForeignKeysEnabled(t *testing.T) {
	database, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	_, err = database.Exec(`CREATE TABLE parents (id INTEGER PRIMARY KEY)`)
	if err != nil {
		t.Fatalf("create parents: %v", err)
	}

	_, err = database.Exec(`CREATE TABLE children (parent_id INTEGER NOT NULL REFERENCES parents(id))`)
	if err != nil {
		t.Fatalf("create children: %v", err)
	}

	_, err = database.Exec(`INSERT INTO children (parent_id) VALUES (?)`, 999)
	if err == nil {
		t.Fatal("insert child: got nil, want foreign key violation")
	}
}

func TestOpen_BusyTimeoutConfigured(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	var busyTimeout int
	if err := database.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		t.Fatalf("PRAGMA busy_timeout: %v", err)
	}

	if busyTimeout != 5000 {
		t.Errorf("busy_timeout: got %d, want %d", busyTimeout, 5000)
	}
}

func TestOpen_MemoryDatabase_UsesSingleConnection(t *testing.T) {
	database, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	_, err = database.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`)
	if err != nil {
		t.Fatalf("create items: %v", err)
	}

	_, err = database.Exec(`INSERT INTO items (name) VALUES (?)`, "lain")
	if err != nil {
		t.Fatalf("insert item: %v", err)
	}

	var name string
	if err := database.QueryRow(`SELECT name FROM items WHERE id = ?`, 1).Scan(&name); err != nil {
		t.Fatalf("query item: %v", err)
	}

	if name != "lain" {
		t.Errorf("name: got %q, want %q", name, "lain")
	}
}

func TestOpen_ReturnsDBTXCompatibleDatabase(t *testing.T) {
	database, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	assertDBTX(t, database)
}

func TestTransaction_IsDBTXCompatible(t *testing.T) {
	database, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()

	transaction, err := database.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer transaction.Rollback()

	assertDBTX(t, transaction)
}

func TestOpenReadOnly_RejectsWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "readonly.db")

	writer, err := OpenWithWrite(path)
	if err != nil {
		t.Fatalf("OpenWithWrite: %v", err)
	}
	if _, err := writer.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`); err != nil {
		writer.Close()
		t.Fatalf("create table: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	database, err := OpenReadOnly(path)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	defer database.Close()

	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&count); err != nil {
		t.Fatalf("query items: %v", err)
	}

	if _, err := database.Exec(`INSERT INTO items (name) VALUES (?)`, "lain"); err == nil {
		t.Fatal("insert item: got nil, want read-only error")
	}
}

func TestOpenWithWriteAppliesPragmas(t *testing.T) {
	database, err := OpenWithWrite(filepath.Join(t.TempDir(), "build.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer database.Close()

	checks := []struct {
		pragma   string
		expected string
	}{
		{pragma: "PRAGMA journal_mode", expected: "off"},
		{pragma: "PRAGMA temp_store", expected: "1"},
		{pragma: "PRAGMA cache_size", expected: "-131072"},
		{pragma: "PRAGMA foreign_keys", expected: "0"},
		{pragma: "PRAGMA locking_mode", expected: "exclusive"},
	}
	for _, check := range checks {
		var value string
		if err := database.QueryRow(check.pragma).Scan(&value); err != nil {
			t.Fatalf("%s: %v", check.pragma, err)
		}
		if value != check.expected {
			t.Errorf("%s = %q, want %q", check.pragma, value, check.expected)
		}
	}
}

func assertDBTX(t *testing.T, database driver.DBTX) {
	t.Helper()

	if database == nil {
		t.Fatal("DBTX: got nil")
	}
}
