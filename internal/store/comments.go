package store

import (
	"context"
	"database/sql"
)

type Comment struct {
	ID         int64      `json:"id"`
	Content    string     `json:"content"`
	PostId     int64      `json:"post_id"`
	UserId     int64      `json:"user_id"`
	CreatedAt  string     `json:"created_at"`
	UserAuthor UserAuthor `json:"author"`
}

type CommentStore struct {
	db *sql.DB
}

func (cs *CommentStore) GetByPostId(ctx context.Context, id int64) ([]Comment, error) {
	query := `
		SELECT c.id, c.content, c.post_id, c.user_id, c.created_at, u.id, u.username
		FROM comments c
		JOIN users u on u.id = c.user_id
		WHERE c.post_id = $1
		ORDER BY c.created_at DESC
	`
	comments := []Comment{}
	rows, err := cs.db.QueryContext(
		ctx,
		query,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		comment := Comment{}
		err := rows.Scan(
			&comment.ID,
			&comment.Content,
			&comment.PostId,
			&comment.UserId,
			&comment.CreatedAt,
			&comment.UserAuthor.ID,
			&comment.UserAuthor.Username,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return comments, nil
}

func (cs *CommentStore) Create(ctx context.Context, comment *Comment) error {
	query := `
		INSERT INTO comments (content, post_id, user_id)
		VALUES ($1, $2, $3) RETURNING id, created_at
	`
	err := cs.db.QueryRowContext(
		ctx,
		query,
		comment.Content,
		comment.PostId,
		comment.UserId,
	).Scan(
		&comment.ID,
		&comment.CreatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}
