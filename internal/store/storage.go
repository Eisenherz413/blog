package store

import (
	"context"
	"database/sql"
	"errors"
)

var (
	ErrNotFound = errors.New("record not found")
)

type Storage struct {
	Users interface {
		Create(context.Context) error
	}
	Posts interface {
		Create(ctx context.Context, p *Post) error
		GetById(ctx context.Context, id int64) (*Post, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Users: &UserStore{db},
		Posts: &PostStore{db},
	}
}
