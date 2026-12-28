package store

import (
	"context"
	"database/sql"
)

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type UserAuthor struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
}

type UserStore struct {
	db *sql.DB
}

func (us *UserStore) Create(context.Context) error {
	return nil
}
