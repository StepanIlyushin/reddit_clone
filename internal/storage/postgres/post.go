package postgres

import (
	"context"
	"database/sql"
	"errors"
	"redditclone/internal/post"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrPostNotFound = errors.New("post not found")
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) List(ctx context.Context) ([]post.Post, error) {
	query := `SELECT CAST(p.id AS text), p.title, p.category, p.score, p.created, p.views, p.upvote_percentage,
    p.type, p.body_text, p.url, 
	CAST(u.id AS text), u.username 
	FROM posts AS p JOIN users u ON u.id = p.author_id 
	ORDER BY p.score DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := []post.Post{}
	for rows.Next() {
		var p post.Post
		err := rows.Scan(&p.ID, &p.Title, &p.Category, &p.Score, &p.Created, &p.Views,
			&p.UpvotePercentage, &p.Type, &p.Text, &p.URL, &p.Author.ID, &p.Author.Username)
		if err != nil {
			return nil, err
		}
		p.Votes, err = r.GetVotesByPostID(ctx, p.ID)
		if err != nil {
			if errors.Is(err, ErrPostNotFound) {
				return nil, ErrPostNotFound
			}
			return nil, err
		}
		p.Comments, err = r.GetCommentsByPostID(ctx, p.ID)
		if err != nil {
			if errors.Is(err, ErrPostNotFound) {
				return nil, ErrPostNotFound
			}
			return nil, err
		}
		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func (r *PostRepository) GetVotesByPostID(ctx context.Context, postID string) ([]post.Vote, error) {
	query := `SELECT CAST(user_id AS text), vote FROM votes WHERE post_id = CAST($1 AS int)`
	rows, err := r.db.QueryContext(ctx, query, postID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	defer rows.Close()

	votes := []post.Vote{}
	for rows.Next() {
		var v post.Vote
		if err := rows.Scan(&v.User, &v.Vote); err != nil {
			return nil, err
		}
		votes = append(votes, v)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return votes, nil
}

func (r *PostRepository) GetCommentsByPostID(ctx context.Context, postID string) ([]post.Comment, error) {
	query := `SELECT CAST(c.id AS text), c.body, c.created, CAST(u.id AS text), u.username
		FROM comments AS c
		JOIN users u ON u.id = c.author_id
		WHERE c.post_id = CAST($1 AS int)
		ORDER BY c.created ASC`
	rows, err := r.db.QueryContext(ctx, query, postID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	defer rows.Close()

	comments := []post.Comment{}
	for rows.Next() {
		var c post.Comment
		if err := rows.Scan(&c.ID, &c.Body, &c.Created, &c.Author.ID, &c.Author.Username); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}
