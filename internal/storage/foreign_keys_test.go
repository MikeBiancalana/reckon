package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestNewDatabase_ForeignKeysEnabledOnEveryPooledConnection(t *testing.T) {
	db, err := NewDatabase(filepath.Join(t.TempDir(), "foreign-keys.db"))
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer db.Close()

	sqlDB := db.DB()
	sqlDB.SetMaxOpenConns(2)
	ctx := context.Background()
	first, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatalf("open first connection: %v", err)
	}
	defer first.Close()
	// Hold the first connection while opening the second so the pool cannot
	// simply reuse it for both checks.
	second, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatalf("open second connection: %v", err)
	}
	defer second.Close()

	for _, conn := range []struct {
		name string
		conn *sql.Conn
	}{{"first", first}, {"second", second}} {
		var enabled int
		if err := conn.conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&enabled); err != nil {
			t.Errorf("%s connection: query foreign_keys: %v", conn.name, err)
			continue
		}
		if enabled != 1 {
			t.Errorf("%s connection: foreign_keys = %d, want 1", conn.name, enabled)
		}
	}
}
