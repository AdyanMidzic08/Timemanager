// Package store keeps users, repos and time entries in Postgres.
package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The embed directive copies the SQL files into the compiled binary, so the Docker
// image needs no extra files and migrations always match the code.
//
//go:embed migrations/*.sql
var migrations embed.FS

var ErrNotFound = errors.New("not found")

type Store struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Store { return &Store{db: db} }

// Entry is one work session. EndedAt is a pointer because it is nil (NULL)
// while the timer is still running.
type Entry struct {
	ID          int64      `json:"id" db:"id"`
	Owner       string     `json:"owner" db:"owner"`
	Repo        string     `json:"repo" db:"repo"`
	IssueNumber int        `json:"issue_number" db:"issue_number"`
	IssueTitle  string     `json:"issue_title" db:"issue_title"`
	StartedAt   time.Time  `json:"started_at" db:"started_at"`
	EndedAt     *time.Time `json:"ended_at" db:"ended_at"`
	Note        string     `json:"note" db:"note"`
}

const selectEntry = `SELECT e.id, r.owner, r.name AS repo, e.issue_number, e.issue_title,
	e.started_at, e.ended_at, e.note
	FROM time_entries e JOIN repos r ON r.id = e.repo_id `

// Migrate runs every migrations/*.sql file not yet recorded, in name order.
func (s *Store) Migrate(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		sql, err := migrations.ReadFile(f)
		if err != nil {
			return err
		}
		// Each migration and its record are one transaction: all or nothing.
		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, `INSERT INTO schema_migrations VALUES ($1) ON CONFLICT DO NOTHING`, f)
			if err != nil || tag.RowsAffected() == 0 {
				return err // already applied (or failed)
			}
			_, err = tx.Exec(ctx, string(sql))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s: %w", f, err)
		}
	}
	return nil
}

// Running returns the running entry, or nil if no timer runs.
func (s *Store) Running(ctx context.Context) (*Entry, error) {
	e, err := s.one(ctx, selectEntry+`WHERE e.ended_at IS NULL`)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	return e, err
}

// Start stops the running timer (if any) and starts a new one, atomically.
func (s *Store) Start(ctx context.Context, owner, repo string, issue int, title string) (*Entry, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var repoID int64
		err := tx.QueryRow(ctx, `
			WITH u AS (
				INSERT INTO users (username) VALUES ($1)
				ON CONFLICT (username) DO UPDATE SET username = EXCLUDED.username
				RETURNING id)
			INSERT INTO repos (user_id, owner, name) SELECT id, $1, $2 FROM u
			ON CONFLICT (owner, name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id`, owner, repo).Scan(&repoID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE time_entries SET ended_at = now() WHERE ended_at IS NULL`); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO time_entries (repo_id, issue_number, issue_title)
			VALUES ($1, $2, $3) RETURNING id`, repoID, issue, title).Scan(&id)
	})
	if err != nil {
		return nil, err
	}
	return s.one(ctx, selectEntry+`WHERE e.id = $1`, id)
}

// Stop ends the running timer and stores the note. Returns nil if none ran.
func (s *Store) Stop(ctx context.Context, note string) (*Entry, error) {
	var id int64
	err := s.db.QueryRow(ctx, `UPDATE time_entries SET ended_at = now(), note = $1
		WHERE ended_at IS NULL RETURNING id`, note).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.one(ctx, selectEntry+`WHERE e.id = $1`, id)
}

// Entries lists all sessions of a repo, oldest first.
func (s *Store) Entries(ctx context.Context, owner, repo string) ([]Entry, error) {
	rows, err := s.db.Query(ctx, selectEntry+`WHERE r.owner = $1 AND r.name = $2 ORDER BY e.started_at, e.id`, owner, repo)
	if err != nil {
		return nil, err
	}
	// CollectRows maps each row onto the struct fields by their `db` tags.
	return pgx.CollectRows(rows, pgx.RowToStructByName[Entry])
}

// UpdateEntry corrects start, end and note of a session.
func (s *Store) UpdateEntry(ctx context.Context, id int64, start time.Time, end *time.Time, note string) (*Entry, error) {
	tag, err := s.db.Exec(ctx, `UPDATE time_entries SET started_at = $2, ended_at = $3, note = $4 WHERE id = $1`,
		id, start, end, note)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.one(ctx, selectEntry+`WHERE e.id = $1`, id)
}

func (s *Store) DeleteEntry(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM time_entries WHERE id = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) one(ctx context.Context, sql string, args ...any) (*Entry, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	e, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[Entry])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return e, err
}
