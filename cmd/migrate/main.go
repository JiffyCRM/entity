package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	upFilePattern   = regexp.MustCompile(`^(\d+)_.*\.up\.sql$`)
	downFilePattern = regexp.MustCompile(`^(\d+)_.*\.down\.sql$`)
)

type fileSet struct {
	up   map[int64]string
	down map[int64]string
}

func loadMigrationsDir(dir string) (*fileSet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migration directory: %w", err)
	}

	files := &fileSet{
		up:   make(map[int64]string),
		down: make(map[int64]string),
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if match := upFilePattern.FindStringSubmatch(name); match != nil {
			version, err := strconv.ParseInt(match[1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse migration version %q: %w", name, err)
			}
			files.up[version] = filepath.Join(dir, name)
			continue
		}
		if match := downFilePattern.FindStringSubmatch(name); match != nil {
			version, err := strconv.ParseInt(match[1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse migration version %q: %w", name, err)
			}
			files.down[version] = filepath.Join(dir, name)
		}
	}

	if len(files.up) == 0 {
		return nil, fmt.Errorf("no up migrations found in %s", dir)
	}

	return files, nil
}

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}
	if direction != "up" && direction != "down" {
		fmt.Fprintln(os.Stderr, "usage: migrate [up|down]")
		os.Exit(2)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required")
		os.Exit(1)
	}

	migrationDir := os.Getenv("MIGRATION_DIR")
	if migrationDir == "" {
		migrationDir = "migrations"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create database pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ping database: %v\n", err)
		os.Exit(1)
	}

	if err := ensureSchemaMigrations(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "ensure schema_migrations: %v\n", err)
		os.Exit(1)
	}

	switch direction {
	case "up":
		runUp(ctx, pool, migrationDir)
	case "down":
		runDown(ctx, pool, migrationDir)
	}
}

func ensureSchemaMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    BIGINT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`)
	return err
}

func loadAppliedVersions(ctx context.Context, pool *pgxpool.Pool) (map[int64]bool, error) {
	rows, err := pool.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	versions := make(map[int64]bool)
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		versions[v] = true
	}
	return versions, rows.Err()
}

func readMigrationFile(path string) (string, error) {
	data, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func runUp(ctx context.Context, pool *pgxpool.Pool, migrationDir string) {
	files, err := loadMigrationsDir(migrationDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load migrations: %v\n", err)
		os.Exit(1)
	}

	appliedVersions, err := loadAppliedVersions(ctx, pool)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load applied versions: %v\n", err)
		os.Exit(1)
	}

	var versions []int64
	for v := range files.up {
		versions = append(versions, v)
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i] < versions[j] })

	conn, err := pool.Acquire(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "acquire connection: %v\n", err)
		os.Exit(1)
	}
	defer conn.Release()

	for _, version := range versions {
		if appliedVersions[version] {
			continue
		}

		body, err := readMigrationFile(files.up[version])
		if err != nil {
			fmt.Fprintf(os.Stderr, "read migration %s: %v\n", files.up[version], err)
			os.Exit(1)
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "begin migration %d: %v\n", version, err)
			os.Exit(1)
		}

		if _, err := tx.Exec(ctx, body); err != nil {
			_ = tx.Rollback(ctx)
			fmt.Fprintf(os.Stderr, "apply migration %d: %v\n", version, err)
			os.Exit(1)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			_ = tx.Rollback(ctx)
			fmt.Fprintf(os.Stderr, "record migration %d: %v\n", version, err)
			os.Exit(1)
		}
		if err := tx.Commit(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "commit migration %d: %v\n", version, err)
			os.Exit(1)
		}

		fmt.Printf("applied migration: %d\n", version)
	}
}

func runDown(ctx context.Context, pool *pgxpool.Pool, migrationDir string) {
	files, err := loadMigrationsDir(migrationDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load migrations: %v\n", err)
		os.Exit(1)
	}

	var latest int64
	err = pool.QueryRow(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&latest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "find latest migration: %v\n", err)
		os.Exit(1)
	}
	if latest == 0 {
		fmt.Println("no applied migrations to roll back")
		return
	}

	downFile, ok := files.down[latest]
	if !ok {
		fmt.Fprintf(os.Stderr, "missing down migration for version %d\n", latest)
		os.Exit(1)
	}

	body, err := readMigrationFile(downFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read migration %s: %v\n", downFile, err)
		os.Exit(1)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "begin rollback %d: %v\n", latest, err)
		os.Exit(1)
	}

	if _, err := tx.Exec(ctx, body); err != nil {
		_ = tx.Rollback(ctx)
		fmt.Fprintf(os.Stderr, "roll back migration %d: %v\n", latest, err)
		os.Exit(1)
	}
	if _, err := tx.Exec(ctx, "DELETE FROM schema_migrations WHERE version = $1", latest); err != nil {
		_ = tx.Rollback(ctx)
		fmt.Fprintf(os.Stderr, "remove migration record %d: %v\n", latest, err)
		os.Exit(1)
	}
	if err := tx.Commit(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "commit rollback %d: %v\n", latest, err)
		os.Exit(1)
	}

	fmt.Printf("rolled back migration: %d\n", latest)
}
