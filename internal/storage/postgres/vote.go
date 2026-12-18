package postgres

import (
	"context"
	"errors"
	"redditclone/internal/post"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *PostRepository) AddVote(ctx context.Context, postID string, userID string, voteVal int) (post.Post, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return post.Post{}, err
	}
	defer tx.Rollback()

	if voteVal == 0 {
		query := `DELETE FROM votes WHERE post_id = CAST($1 AS int) AND user_id = CAST($2 AS int)`
		_, err = tx.ExecContext(ctx, query, postID, userID)
	} else {
		query := `INSERT INTO votes (post_id, user_id, vote) VALUES ($1, $2, $3)
			ON CONFLICT (post_id, user_id) DO UPDATE SET vote = EXCLUDED.vote`
		_, err = tx.ExecContext(ctx, query, postID, userID, voteVal)
	}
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

	updateQuery := `UPDATE posts SET score = COALESCE((SELECT SUM(vote) FROM votes WHERE post_id = $1), 0),
    	upvote_percentage = COALESCE(
        (SELECT CAST(FLOOR(100.0 * COUNT(*) FILTER (WHERE vote = 1) / NULLIF(COUNT(*), 0)) AS int)
         FROM votes WHERE post_id = $1),0) WHERE id = $1`
	result, err := tx.ExecContext(ctx, updateQuery, postID)
	if err != nil {
		return post.Post{}, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return post.Post{}, err
	}
	if rowsAffected == 0 {
		return post.Post{}, ErrPostNotFound
	}

	if err := tx.Commit(); err != nil {
		return post.Post{}, err
	}

	return r.GetPostByID(ctx, postID)
}
