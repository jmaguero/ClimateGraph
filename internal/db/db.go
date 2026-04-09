package db

import (
	"context"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a connection pool to PostgreSQL.
func Connect(dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("db ping: %w", err)
	}
	return pool, nil
}

// Migrate runs SQL migrations from the ./migrations directory.
func Migrate(dsn string) error {
	return MigrateFromPath(dsn, "migrations")
}

// MigrateFromPath runs SQL migrations from the given directory path.
// Useful in tests where the working directory differs from the project root.
func MigrateFromPath(dsn, migrationsPath string) error {
	pgDSN := "pgx5://" + dsn[len("postgres://"):]
	m, err := migrate.New("file://"+migrationsPath, pgDSN)
	if err != nil {
		return fmt.Errorf("migrate.New: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
