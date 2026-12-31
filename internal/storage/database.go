// Package storage opens the SQLite database that holds checklists.
package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// schema holds the checklist tables. Databases from earlier versions also hold
// tables for tasks, notes and journals; they are left as they are.
const schema = `
-- Checklist templates
CREATE TABLE IF NOT EXISTS checklist_templates (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

-- Checklist template items
CREATE TABLE IF NOT EXISTS checklist_template_items (
    id TEXT PRIMARY KEY,
    template_id TEXT NOT NULL,
    text TEXT NOT NULL,
    position INTEGER NOT NULL,
    FOREIGN KEY (template_id) REFERENCES checklist_templates(id) ON DELETE CASCADE
);

-- Checklist runs (instances of a template)
CREATE TABLE IF NOT EXISTS checklist_runs (
    id TEXT PRIMARY KEY,
    template_id TEXT NOT NULL,
    template_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    started_at INTEGER NOT NULL,
    completed_at INTEGER,
    FOREIGN KEY (template_id) REFERENCES checklist_templates(id) ON DELETE CASCADE
);

-- Checklist run items (per-run item state)
CREATE TABLE IF NOT EXISTS checklist_run_items (
    id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL,
    template_item_id TEXT NOT NULL,
    text TEXT NOT NULL,
    position INTEGER NOT NULL,
    checked INTEGER NOT NULL DEFAULT 0,
    checked_at INTEGER,
    FOREIGN KEY (run_id) REFERENCES checklist_runs(id) ON DELETE CASCADE
);

-- Indices for faster queries
CREATE INDEX IF NOT EXISTS idx_checklist_template_items_template ON checklist_template_items(template_id);
CREATE INDEX IF NOT EXISTS idx_checklist_runs_template ON checklist_runs(template_id);
CREATE INDEX IF NOT EXISTS idx_checklist_runs_status ON checklist_runs(status);
CREATE INDEX IF NOT EXISTS idx_checklist_run_items_run ON checklist_run_items(run_id);
`

// Database wraps a SQL database connection
type Database struct {
	db *sql.DB
}

// NewDatabase creates a new database connection and initializes the schema
func NewDatabase(path string) (*Database, error) {
	// DSN pragmas run whenever the driver opens a connection, so foreign-key
	// enforcement does not depend on which pooled connection receives a write.
	db, err := sql.Open("sqlite", path+"?_journal=WAL&_timeout=5000&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Initialize schema
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &Database{db: db}, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// DB returns the underlying database connection
func (d *Database) DB() *sql.DB {
	return d.db
}

// BeginTx starts a new transaction
func (d *Database) BeginTx() (*sql.Tx, error) {
	return d.db.Begin()
}
