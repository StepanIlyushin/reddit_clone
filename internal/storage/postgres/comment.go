package postgres

import (
	"context"
	"errors"
	"redditclone/internal/post"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrCommentNotFound  = errors.New("comment not found")
	ErrInvalidCommentID = errors.New("invalid comment id")
)

func (r *PostRepository) CreateComment(ctx context.Context, postID string, userID string, body string) (post.Post, error) {
	query := "INSERT INTO comments (post_id, author_id, body) VALUES (CAST($1 AS int), CAST($2 AS int), $3)"
	_, err := r.db.ExecContext(ctx, query, postID, userID, body)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				return post.Post{}, ErrPostNotFound
			}
			if pgErr.Code == "22P02" {
				return post.Post{}, ErrInvalidPostID
			}
		}
		return post.Post{}, err
	}
	return r.GetPostByID(ctx, postID)
}

func (r *PostRepository) DeleteComment(ctx context.Context, postID string, commentID string) (post.Post, error) {
	query := "DELETE FROM comments WHERE id = CAST($1 AS int)"
	result, err := r.db.ExecContext(ctx, query, commentID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return post.Post{}, ErrInvalidCommentID
		}
		return post.Post{}, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return post.Post{}, err
	}
	if rowsAffected == 0 {
		return post.Post{}, ErrCommentNotFound
	}

	return r.GetPostByID(ctx, postID)
}
