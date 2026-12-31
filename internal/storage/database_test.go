package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestNewDatabase_LeavesOlderTablesAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := old.Exec("CREATE TABLE tasks (id TEXT, text TEXT); INSERT INTO tasks VALUES ('a', 'keep me')"); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	db, err := NewDatabase(path)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer db.Close()

	var text string
	if err := db.DB().QueryRow("SELECT text FROM tasks WHERE id = 'a'").Scan(&text); err != nil || text != "keep me" {
		t.Errorf("old row = %q, %v; want it untouched", text, err)
	}
	if _, err := db.DB().Exec("SELECT id FROM checklist_templates"); err != nil {
		t.Errorf("checklist tables missing: %v", err)
	}
}
