package page

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"time"

	_ "github.com/mattn/go-sqlite3" // we need dis
	migrate "github.com/rubenv/sql-migrate"
)

var migrations = &migrate.MemoryMigrationSource{Migrations: []*migrate.Migration{
	{
		Id: "1",
		Up: []string{`
			CREATE TABLE pages (
				id                INTEGER PRIMARY KEY ASC,
				url               TEXT NOT NULL,
				submitted_at_nano INTEGER NOT NULL,
				UNIQUE (url)
			) STRICT;

			CREATE INDEX pages_submitted_at_nano ON pages (submitted_at_nano);
		`},
	},
}}

type pageSQLiteRow struct {
	id              uint64
	url             string
	submittedAtNano int64
}

var _ Store = (*SQLiteStore)(nil)

// SQLiteStore implements the Store interface via an SQLite database.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore returns a new SQLiteStore at the given path, initializing it
// if it doesn't already exist. Close should be called when the instance is no
// longer needed. If path is `:memory:` then the database will be in-memory
// only.
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("opening sqlite file at %q: %w", path, err)
	}

	// go-sqlite doesn't support multiple go-routines, this is equivalent to
	// wrapping each call to the db in a mutex.
	db.SetMaxOpenConns(1)

	if _, err := migrate.Exec(db, "sqlite3", migrations, migrate.Up); err != nil {
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return &SQLiteStore{db}, nil
}

// Close cleans up all resources held by the SQLiteStore.
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// Submit implements the method for the Store interface.
func (s *SQLiteStore) Submit(
	ctx context.Context, now time.Time, url *url.URL,
) (
	uint64, error,
) {
	res, err := s.db.ExecContext(
		ctx,
		`INSERT INTO pages (url, submitted_at_nano)
		VALUES (?, ?)
		ON CONFLICT DO NOTHING`,
		url.String(),
		now.UnixNano(),
	)
	if err != nil {
		return 0, fmt.Errorf("inserting: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("getting insert id: %w", err)
	}

	return uint64(id), nil
}

// Get implements the method for the Store interface.
func (s *SQLiteStore) Get(ctx context.Context, id uint64) (Page, error) {
	var row pageSQLiteRow
	err := s.db.
		QueryRowContext(
			ctx,
			`SELECT id, url, submitted_at_nano FROM pages WHERE id = ?`,
			id,
		).
		Scan(&row.id, &row.url, &row.submittedAtNano)

	if errors.Is(err, sql.ErrNoRows) {
		return Page{}, ErrNotFound
	} else if err != nil {
		return Page{}, fmt.Errorf("selecting: %w", err)
	}

	u, err := url.Parse(row.url)
	if err != nil {
		return Page{}, fmt.Errorf("url %q not parseable: %w", row.url, err)
	}

	return Page{
		ID:          row.id,
		URL:         u,
		SubmittedAt: time.Unix(0, row.submittedAtNano).UTC(),
	}, nil
}

// HighestID implements the method for the Store interface.
func (s *SQLiteStore) HighestID(ctx context.Context) (uint64, error) {
	var id uint64
	err := s.db.
		QueryRowContext(ctx, `SELECT id FROM pages ORDER BY id DESC LIMIT 1`).
		Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}

	return id, err
}

// GetStatistics implements the method for the Store interface.
func (s *SQLiteStore) GetStatistics(
	ctx context.Context, now time.Time,
) (
	Statistics, error,
) {
	var (
		numPages            uint64
		lastSubmittedAtNano int64
		submissionsLast24H  uint64
	)

	err := s.db.
		QueryRowContext(
			ctx,
			`SELECT id, submitted_at_nano FROM pages ORDER BY id DESC LIMIT 1`,
		).
		Scan(&numPages, &lastSubmittedAtNano)

	if errors.Is(err, sql.ErrNoRows) {
		return Statistics{}, nil
	} else if err != nil {
		return Statistics{}, fmt.Errorf("selecting most recent page: %w", err)
	}

	err = s.db.
		QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM pages WHERE submitted_at_nano > ?`,
			now.Add(-24*time.Hour).UnixNano(),
		).
		Scan(&submissionsLast24H)

	if err != nil {
		return Statistics{}, fmt.Errorf("counting submissions last 24 hour")
	}

	return Statistics{
		NumPages:           numPages,
		LastSubmission:     time.Unix(0, lastSubmittedAtNano).UTC(),
		SubmissionsLast24H: submissionsLast24H,
	}, nil
}
