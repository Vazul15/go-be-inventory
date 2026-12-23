package inventoryRepository

import (
	"database/sql"
	"fmt"

	"inventory/internal/connector/db/sqlc"
)

type Repository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func New(db *sql.DB, queries *sqlc.Queries) (*Repository, error) {
	if db == nil {
		return nil, fmt.Errorf("inventory repository: database must not be nil")
	}
	if queries == nil {
		return nil, fmt.Errorf("inventory repository: queries must not be nil")
	}
	return &Repository{db: db, queries: queries}, nil
}

func MustNew(db *sql.DB, queries *sqlc.Queries) *Repository {
	repository, err := New(db, queries)
	if err != nil {
		panic(err)
	}
	return repository
}
