package store

import (
	"context"
	"database/sql"
	"errors"
)

type PostStore struct {
	db *sql.DB
}

type Post struct {
	ID         int64      `json:"id"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	UserId     int64      `json:"user_id"`
	CreatedAt  string     `json:"created_at"`
	UpdatedAt  string     `json:"updated_at"`
	Comments   []Comment  `json:"comments"`
	UserAuthor UserAuthor `json:"author"`
}

func (ps *PostStore) Create(ctx context.Context, post *Post) error {
	query := `
		INSERT INTO posts (title, body, user_id)
		VALUES ($1, $2, $3) RETURNING id, created_at, updated_at
	`
	err := ps.db.QueryRowContext(
		ctx,
		query,
		post.Title,
		post.Body,
		post.UserId,
	).Scan(
		&post.ID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}

func (ps *PostStore) GetById(ctx context.Context, id int64) (*Post, error) {
	query := `
		SELECT p.id, p.user_id, p.title, p.body, p.created_at, p.updated_at, u.username, u.id
		FROM posts p
		JOIN users u on u.id = p.user_id
		WHERE p.id = $1
	`
	post := Post{}
	err := ps.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&post.ID,
		&post.UserId,
		&post.Title,
		&post.Body,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.UserAuthor.ID,
		&post.UserAuthor.Username,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return &post, nil
}

func (ps *PostStore) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM posts
		WHERE id = $1 
		`
	res, err := ps.db.ExecContext(
		ctx,
		query,
		id,
	)
	if err != nil {
		return err
	}
	num, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if num == 0 {
		return ErrNotFound
	}

	return nil
}

func (ps *PostStore) Update(ctx context.Context, post *Post) error {
	query := `
		UPDATE posts SET title = $2, body = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	err := ps.db.QueryRowContext(
		ctx,
		query,
		post.ID,
		post.Title,
		post.Body,
	).Scan(
		&post.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}
