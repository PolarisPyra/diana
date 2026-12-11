package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Migrations are goose-format SQL files embedded in the binary. Each file
// runs inside a transaction, so a failed migration leaves nothing behind.
//
//go:embed migrations/*.sql
var migrationFS embed.FS

type migration struct {
	Version int64
	Name    string
	Up      string
	Down    string
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, err
	}
	var out []migration
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		v, err := strconv.ParseInt(strings.SplitN(name, "_", 2)[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("migration %s: bad version prefix", name)
		}
		b, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return nil, err
		}
		text := string(b)
		up, down := text, ""
		if i := strings.Index(text, "-- +goose Down"); i >= 0 {
			up, down = text[:i], text[i:]
		}
		out = append(out, migration{Version: v, Name: name, Up: up, Down: down})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

const versionTable = "goose_db_version"

var createTableRe = regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?"?([A-Za-z0-9_]+)"?`)

// TableOrder lists the tables in the order the migrations create them,
// which is a valid foreign-key order for bulk loading.
func TableOrder() ([]string, error) {
	ms, err := loadMigrations()
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range ms {
		for _, sm := range createTableRe.FindAllStringSubmatch(m.Up, -1) {
			if !seen[sm[1]] {
				seen[sm[1]] = true
				out = append(out, sm[1])
			}
		}
	}
	return out, nil
}

func (d *DB) ensureVersionTable(ctx context.Context) error {
	_, err := d.Pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS goose_db_version (
		id SERIAL PRIMARY KEY,
		version_id BIGINT NOT NULL,
		is_applied BOOLEAN NOT NULL,
		tstamp TIMESTAMP NOT NULL DEFAULT now()
	)`)
	return err
}

// SchemaVersion returns the highest applied migration version.
func (d *DB) SchemaVersion(ctx context.Context) (int64, error) {
	if err := d.ensureVersionTable(ctx); err != nil {
		return 0, err
	}
	var v *int64
	err := d.Pool.QueryRow(ctx, `SELECT max(version_id) FROM goose_db_version WHERE is_applied AND version_id > 0`).Scan(&v)
	if err != nil || v == nil {
		return 0, err
	}
	return *v, nil
}

// MigrateUp applies every pending migration up to target (0 = latest).
func (d *DB) MigrateUp(ctx context.Context, target int64) ([]string, error) {
	ms, err := loadMigrations()
	if err != nil {
		return nil, err
	}
	cur, err := d.SchemaVersion(ctx)
	if err != nil {
		return nil, err
	}
	var applied []string
	for _, m := range ms {
		if m.Version <= cur || (target > 0 && m.Version > target) {
			continue
		}
		err := pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, m.Up); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)`, m.Version)
			return err
		})
		if err != nil {
			return applied, fmt.Errorf("migration %s: %w", m.Name, err)
		}
		applied = append(applied, m.Name)
	}
	return applied, nil
}

// MigrateDown rolls back migrations above target.
func (d *DB) MigrateDown(ctx context.Context, target int64) ([]string, error) {
	ms, err := loadMigrations()
	if err != nil {
		return nil, err
	}
	cur, err := d.SchemaVersion(ctx)
	if err != nil {
		return nil, err
	}
	var undone []string
	for i := len(ms) - 1; i >= 0; i-- {
		m := ms[i]
		if m.Version > cur || m.Version <= target {
			continue
		}
		err := pgx.BeginFunc(ctx, d.Pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, m.Down); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `DELETE FROM goose_db_version WHERE version_id = $1`, m.Version)
			return err
		})
		if err != nil {
			return undone, fmt.Errorf("rollback %s: %w", m.Name, err)
		}
		undone = append(undone, m.Name)
	}
	return undone, nil
}

// Migrations lists the embedded migration file names and versions.
func Migrations() ([]string, error) {
	ms, err := loadMigrations()
	if err != nil {
		return nil, err
	}
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Name
	}
	return out, nil
}
