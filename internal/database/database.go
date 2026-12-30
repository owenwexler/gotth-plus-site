// Package database opens the site's database and brings its schema up to date.
package database

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// preparedStatements is how many different statements are kept prepared.
const preparedStatements = 500

// ConnectDb opens the SQLite database at path (created if it does not exist, readable by its owner only). Every connection uses WAL
// journaling, so readers never block the writer, and waits up to five seconds for a lock before failing.
// Foreign keys are enforced.
func ConnectDb(path string) (*gorm.DB, error) {
	if err := createPrivate(path); err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", path)

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: queryLogger{},
		// Connections keep their parsed statements. Capped, because an IN list of another length is
		// another statement.
		PrepareStmt:        true,
		PrepareStmtMaxSize: preparedStatements,
		PrepareStmtTTL:     time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return db, nil
}

// createPrivate creates a missing database file so that only its owner can read it. SQLite would use the
// umask, usually readable by everyone; it gives the -wal and -shm files the mode of the main file. The mode
// of an existing file is the operator's choice and stays.
func createPrivate(path string) error {
	// the driver also takes options after the name, and a file: URL
	name, options, _ := strings.Cut(strings.TrimPrefix(path, "file:"), "?")
	if name == "" || name == ":memory:" || strings.Contains(options, "mode=memory") {
		return nil
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0o600)
	if errors.Is(err, fs.ErrPermission) {
		return nil // a read-only file is SQLite's to open or refuse
	}
	if err != nil {
		return err
	}

	return f.Close()
}
