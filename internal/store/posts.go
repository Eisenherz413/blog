package store

import (
	"context"
	"database/sql"
)

type PostStore struct {
	db *sql.DB
}

func (ps *PostStore) Create(context.Context) error {
	return nil
}
