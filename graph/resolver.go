package graph

import (
	"github.com/jmaguero/climategraph/internal/db"
)

// Resolver is the root resolver that holds application-level dependencies.
type Resolver struct {
	repo *db.Repository
}

// NewResolver creates a Resolver wired with the given repository.
func NewResolver(repo *db.Repository) *Resolver {
	return &Resolver{repo: repo}
}
