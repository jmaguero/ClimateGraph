package db

import "github.com/jackc/pgx/v5/pgxpool"

// Repository wraps the connection pool and exposes data-access methods.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
