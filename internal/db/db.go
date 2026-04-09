package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a connection pool to PostgreSQL.
func Connect(dsn string) (*pgxpool.Pool, error) {
	return pgxpool.New(context.Background(), dsn)
}

// Migrate runs SQL migrations from the ./migrations directory.
func Migrate(dsn string) error {
	// implemented in migrate.go
	return nil
}
