package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	migrationFilePattern      = regexp.MustCompile(`^(\d{6})_([a-z0-9][a-z0-9_-]*)\.(up|down)\.sql$`)
	transactionControlPattern = regexp.MustCompile(`(?m)^\s*(begin|commit|rollback)\s*;`)
)

type Migration struct {
	Version  int64
	Name     string
	UpPath   string
	DownPath string
	Checksum string
}

type AppliedMigration struct {
	Version     int64
	Name        string
	Checksum    string
	AppliedAt   time.Time
	ExecutionMS int64
}

type Runner struct {
	db        *sql.DB
	directory string
	lockKey   string
	now       func() time.Time
	output    func(string, ...any)
}

func NewRunner(db *sql.DB, directory string) *Runner {
	return &Runner{
		db:        db,
		directory: directory,
		lockKey:   "realestate-schema-migrations",
		now:       time.Now,
		output:    func(string, ...any) {},
	}
}

func (r *Runner) SetOutput(output func(string, ...any)) {
	if output != nil {
		r.output = output
	}
}

func Discover(directory string) ([]Migration, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read migration directory: %w", err)
	}

	byVersion := make(map[int64]*Migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		matches := migrationFilePattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			if strings.EqualFold(filepath.Ext(entry.Name()), ".sql") {
				return nil, fmt.Errorf("migration SQL file %q does not match NNNNNN_name.up.sql or NNNNNN_name.down.sql", entry.Name())
			}
			continue
		}
		version, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse migration version %q: %w", entry.Name(), err)
		}
		if version <= 0 {
			return nil, fmt.Errorf("migration version must be positive: %q", entry.Name())
		}
		name := matches[2]
		migration := byVersion[version]
		if migration == nil {
			migration = &Migration{Version: version, Name: name}
			byVersion[version] = migration
		} else if migration.Name != name {
			return nil, fmt.Errorf("migration version %d has conflicting names %q and %q", version, migration.Name, name)
		}
		path := filepath.Join(directory, entry.Name())
		if matches[3] == "up" {
			migration.UpPath = path
		} else {
			migration.DownPath = path
		}
	}

	migrations := make([]Migration, 0, len(byVersion))
	for _, migration := range byVersion {
		if migration.UpPath == "" || migration.DownPath == "" {
			return nil, fmt.Errorf("migration %06d_%s must have matching .up.sql and .down.sql files", migration.Version, migration.Name)
		}
		up, err := os.ReadFile(migration.UpPath)
		if err != nil {
			return nil, fmt.Errorf("read up migration: %w", err)
		}
		down, err := os.ReadFile(migration.DownPath)
		if err != nil {
			return nil, fmt.Errorf("read down migration: %w", err)
		}
		hasher := sha256.New()
		_, _ = hasher.Write(up)
		_, _ = hasher.Write([]byte{0})
		_, _ = hasher.Write(down)
		migration.Checksum = hex.EncodeToString(hasher.Sum(nil))
		migrations = append(migrations, *migration)
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Version < migrations[j].Version })
	for index := 1; index < len(migrations); index++ {
		if migrations[index].Version == migrations[index-1].Version {
			return nil, fmt.Errorf("duplicate migration version %d", migrations[index].Version)
		}
	}
	return migrations, nil
}

func (r *Runner) Up(ctx context.Context, steps int) error {
	if steps < 0 {
		return errors.New("migration steps cannot be negative")
	}
	migrations, err := Discover(r.directory)
	if err != nil {
		return err
	}
	return r.withLock(ctx, func(conn *sql.Conn) error {
		if err := ensureLedger(ctx, conn); err != nil {
			return err
		}
		applied, err := readApplied(ctx, conn)
		if err != nil {
			return err
		}
		remaining := steps
		for _, migration := range migrations {
			if current, ok := applied[migration.Version]; ok {
				if current.Name != migration.Name {
					return fmt.Errorf("migration %d changed name after application: database name %q, file name %q", migration.Version, current.Name, migration.Name)
				}
				if current.Checksum != migration.Checksum {
					return fmt.Errorf("migration %06d_%s changed after application: database checksum %s, file checksum %s", migration.Version, migration.Name, current.Checksum, migration.Checksum)
				}
				continue
			}
			if steps > 0 && remaining == 0 {
				break
			}
			if err := r.applyUp(ctx, conn, migration); err != nil {
				return err
			}
			remaining--
		}
		return nil
	})
}

func (r *Runner) Down(ctx context.Context, steps int) error {
	if steps < 0 {
		return errors.New("migration steps cannot be negative")
	}
	migrations, err := Discover(r.directory)
	if err != nil {
		return err
	}
	byVersion := make(map[int64]Migration, len(migrations))
	for _, migration := range migrations {
		byVersion[migration.Version] = migration
	}
	return r.withLock(ctx, func(conn *sql.Conn) error {
		if err := ensureLedger(ctx, conn); err != nil {
			return err
		}
		applied, err := readAppliedList(ctx, conn)
		if err != nil {
			return err
		}
		remaining := steps
		for _, current := range applied {
			if steps > 0 && remaining == 0 {
				break
			}
			migration, ok := byVersion[current.Version]
			if !ok {
				return fmt.Errorf("applied migration %d has no local files", current.Version)
			}
			if current.Name != migration.Name || current.Checksum != migration.Checksum {
				return fmt.Errorf("migration %06d_%s changed after application; rollback refused", migration.Version, migration.Name)
			}
			if err := r.applyDown(ctx, conn, migration); err != nil {
				return err
			}
			remaining--
		}
		return nil
	})
}

func (r *Runner) Status(ctx context.Context) ([]AppliedMigration, error) {
	var result []AppliedMigration
	err := r.withLock(ctx, func(conn *sql.Conn) error {
		if err := ensureLedger(ctx, conn); err != nil {
			return err
		}
		var err error
		result, err = readAppliedList(ctx, conn)
		return err
	})
	return result, err
}

func (r *Runner) applyUp(ctx context.Context, conn *sql.Conn, migration Migration) error {
	statement, err := os.ReadFile(migration.UpPath)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", migration.UpPath, err)
	}
	started := r.now()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %d: %w", migration.Version, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, string(statement)); err != nil {
		return fmt.Errorf("apply migration %06d_%s: %w", migration.Version, migration.Name, err)
	}
	executionMS := r.now().Sub(started).Milliseconds()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO public.schema_migrations (version, name, checksum, execution_ms)
		VALUES ($1, $2, $3, $4)
	`, migration.Version, migration.Name, migration.Checksum, executionMS); err != nil {
		return fmt.Errorf("record migration %d: %w", migration.Version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %d: %w", migration.Version, err)
	}
	r.output("applied %06d_%s (%d ms)", migration.Version, migration.Name, executionMS)
	return nil
}

func (r *Runner) applyDown(ctx context.Context, conn *sql.Conn, migration Migration) error {
	statement, err := os.ReadFile(migration.DownPath)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", migration.DownPath, err)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin rollback %d: %w", migration.Version, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, string(statement)); err != nil {
		return fmt.Errorf("rollback migration %06d_%s: %w", migration.Version, migration.Name, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM public.schema_migrations WHERE version = $1`, migration.Version); err != nil {
		return fmt.Errorf("remove migration record %d: %w", migration.Version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rollback %d: %w", migration.Version, err)
	}
	r.output("reverted %06d_%s", migration.Version, migration.Name)
	return nil
}

func (r *Runner) withLock(ctx context.Context, operation func(*sql.Conn) error) error {
	if r.db == nil {
		return errors.New("migration database is required")
	}
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtext($1))`, r.lockKey); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext($1))`, r.lockKey)
	return operation(conn)
}

func ensureLedger(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS public.schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			execution_ms BIGINT NOT NULL CHECK (execution_ms >= 0)
		)
	`)
	if err != nil {
		return fmt.Errorf("ensure migration ledger: %w", err)
	}
	return nil
}

func readApplied(ctx context.Context, conn *sql.Conn) (map[int64]AppliedMigration, error) {
	list, err := readAppliedList(ctx, conn)
	if err != nil {
		return nil, err
	}
	result := make(map[int64]AppliedMigration, len(list))
	for _, migration := range list {
		result[migration.Version] = migration
	}
	return result, nil
}

func readAppliedList(ctx context.Context, conn *sql.Conn) ([]AppliedMigration, error) {
	rows, err := conn.QueryContext(ctx, `
		SELECT version, name, checksum, applied_at, execution_ms
		FROM public.schema_migrations
		ORDER BY version DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("read migration ledger: %w", err)
	}
	defer rows.Close()
	result := make([]AppliedMigration, 0)
	for rows.Next() {
		var migration AppliedMigration
		if err := rows.Scan(&migration.Version, &migration.Name, &migration.Checksum, &migration.AppliedAt, &migration.ExecutionMS); err != nil {
			return nil, fmt.Errorf("scan migration ledger: %w", err)
		}
		result = append(result, migration)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate migration ledger: %w", err)
	}
	return result, nil
}

func ValidateDirectory(directory string) error {
	migrations, err := Discover(directory)
	if err != nil {
		return err
	}
	if len(migrations) == 0 {
		return errors.New("no paired migrations found")
	}
	for _, migration := range migrations {
		for _, path := range []string{migration.UpPath, migration.DownPath} {
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			if info.Size() == 0 {
				return fmt.Errorf("migration file is empty: %s", path)
			}
			if info.Mode().Type() != 0 {
				return &fs.PathError{Op: "validate", Path: path, Err: errors.New("not a regular file")}
			}
		}
		if strings.TrimSpace(migration.Name) == "" {
			return fmt.Errorf("migration %d has empty name", migration.Version)
		}
		for _, path := range []string{migration.UpPath, migration.DownPath} {
			statement, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			lower := strings.ToLower(string(statement))
			if strings.Contains(lower, "create index concurrently") {
				return fmt.Errorf("transactional migration contains CREATE INDEX CONCURRENTLY: %s", path)
			}
			if transactionControlPattern.Match(statement) {
				return fmt.Errorf("migration contains transaction control managed by the runner: %s", path)
			}
		}
	}
	return nil
}
