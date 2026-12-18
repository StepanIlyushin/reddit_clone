package postgres

import (
	"context"
	"database/sql"
	"errors"
	"redditclone/internal/post"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrPostNotFound  = errors.New("post not found")
	ErrInvalidPostID = errors.New("invalid post id")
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
	ORDER BY p.score DESC, p.created DESC`
	posts, err := r.getPosts(ctx, query)
	if err != nil {
		return nil, err
	}
	return posts, err
}

func (r *PostRepository) getPosts(ctx context.Context, query string, params ...any) ([]post.Post, error) {
	rows, err := r.db.QueryContext(ctx, query, params...)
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
		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := r.getVotesAndComments(ctx, posts); err != nil {
		return nil, err
	}
	return posts, nil
}

// используем батчинг, так как поход через цикл для каждого id поста будет долгим при их большом колличестве
func (r *PostRepository) getVotesAndComments(ctx context.Context, posts []post.Post) error {
	if len(posts) == 0 {
		return nil
	}
	postIDs := make([]string, len(posts))
	postByID := make(map[string]*post.Post, len(posts))
	for i := range posts {
		posts[i].Votes = []post.Vote{}
		posts[i].Comments = []post.Comment{}
		postIDs[i] = posts[i].ID
		postByID[posts[i].ID] = &posts[i]
	}
	pgArray := "{" + strings.Join(postIDs, ",") + "}"

	votesQuery := `SELECT CAST(post_id AS text), CAST(user_id AS text), vote FROM votes WHERE post_id = ANY($1::int[])`
	votesRows, err := r.db.QueryContext(ctx, votesQuery, pgArray)
	if err != nil {
		return err
	}
	defer votesRows.Close()

	for votesRows.Next() {
		var postID string
		var v post.Vote
		if err := votesRows.Scan(&postID, &v.User, &v.Vote); err != nil {
			return err
		}
		if p, ok := postByID[postID]; ok {
			p.Votes = append(p.Votes, v)
		}
	}

	if err := votesRows.Err(); err != nil {
		return err
	}

	commentsQuery := `SELECT CAST(c.post_id AS text), CAST(c.id AS text), c.body, c.created, CAST(u.id AS text), u.username
		FROM comments AS c
		JOIN users u ON u.id = c.author_id
		WHERE c.post_id = ANY($1::int[])
		ORDER BY c.created ASC`

	commentsRows, err := r.db.QueryContext(ctx, commentsQuery, pgArray)
	if err != nil {
		return err
	}
	defer commentsRows.Close()

	for commentsRows.Next() {
		var postID string
		var c post.Comment
		if err := commentsRows.Scan(&postID, &c.ID, &c.Body, &c.Created, &c.Author.ID, &c.Author.Username); err != nil {
			return err
		}
		if p, ok := postByID[postID]; ok {
			p.Comments = append(p.Comments, c)
		}
	}

	return commentsRows.Err()
}

func (r *PostRepository) GetPostByID(ctx context.Context, postID string) (post.Post, error) {
	query := `SELECT CAST(p.id AS text), p.title, p.category, p.score, p.created, p.views, p.upvote_percentage,
    p.type, p.body_text, p.url, 
	CAST(u.id AS text), u.username 
	FROM posts AS p JOIN users u ON u.id = p.author_id 
	WHERE p.id = $1`
	result := r.db.QueryRowContext(ctx, query, postID)

	var p post.Post

	err := result.Scan(&p.ID, &p.Title, &p.Category, &p.Score, &p.Created, &p.Views,
		&p.UpvotePercentage, &p.Type, &p.Text, &p.URL, &p.Author.ID, &p.Author.Username)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.Is(err, sql.ErrNoRows) {
			return post.Post{}, ErrPostNotFound
		}
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return post.Post{}, ErrInvalidPostID
		}
		return post.Post{}, err
	}

	posts := []post.Post{p}
	if err := r.getVotesAndComments(ctx, posts); err != nil {
		return post.Post{}, err
	}
	return posts[0], nil
}

func (r *PostRepository) GetPostAndIncrementViews(ctx context.Context, postID string) (post.Post, error) {
	query := `UPDATE posts AS p
		SET views = p.views + 1
		FROM users AS u
		WHERE p.id = $1 AND u.id = p.author_id
		RETURNING CAST(p.id AS text), p.title, p.category, p.score, p.created, p.views, p.upvote_percentage,
			p.type, p.body_text, p.url, CAST(u.id AS text), u.username`
	result := r.db.QueryRowContext(ctx, query, postID)

	var p post.Post
	err := result.Scan(&p.ID, &p.Title, &p.Category, &p.Score, &p.Created, &p.Views,
		&p.UpvotePercentage, &p.Type, &p.Text, &p.URL, &p.Author.ID, &p.Author.Username)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.Is(err, sql.ErrNoRows) {
			return post.Post{}, ErrPostNotFound
		}
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return post.Post{}, ErrInvalidPostID
		}
		return post.Post{}, err
	}
	posts := []post.Post{p}
	if err := r.getVotesAndComments(ctx, posts); err != nil {
		return post.Post{}, err
	}
	return posts[0], nil
}

func (r *PostRepository) GetPostsByCategory(ctx context.Context, category string) ([]post.Post, error) {
	query := `SELECT CAST(p.id AS text), p.title, p.category, p.score, p.created, p.views, p.upvote_percentage,
    p.type, p.body_text, p.url, 
	CAST(u.id AS text), u.username 
	FROM posts AS p 
	JOIN users u ON u.id = p.author_id 
	WHERE p.category = $1
	ORDER BY p.score DESC, p.created DESC`
	posts, err := r.getPosts(ctx, query, category)
	if err != nil {
		return nil, err
	}
	return posts, err
}

func (r *PostRepository) CreatePost(ctx context.Context, p post.Post) (post.Post, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return post.Post{}, err
	}
	defer tx.Rollback()

	insertPostQuery := `INSERT INTO posts (title, category, author_id, score, views, upvote_percentage, type, body_text, url)
	VALUES ($1, $2, CAST($3 AS int), $4, $5, $6, $7, $8, $9)
	RETURNING CAST(id AS text), created`
	result := tx.QueryRowContext(ctx, insertPostQuery, p.Title,
		p.Category,
		p.Author.ID,
		p.Score,
		p.Views,
		p.UpvotePercentage,
		p.Type,
		p.Text,
		p.URL)
	err = result.Scan(&p.ID, &p.Created)
	if err != nil {
		return post.Post{}, err
	}

	insertVoteQuery := `INSERT INTO votes (post_id, user_id, vote)
	VALUES (CAST($1 AS int), CAST($2 AS int), 1)`

	_, err = tx.ExecContext(ctx, insertVoteQuery, p.ID, p.Author.ID)
	if err != nil {
		return post.Post{}, err
	}

	if err := tx.Commit(); err != nil {
		return post.Post{}, err
	}
	return p, nil
}

func (r *PostRepository) GetPostsByUsername(ctx context.Context, username string) ([]post.Post, error) {
	var userID string
	checkQuery := `SELECT CAST(id AS text) FROM users WHERE LOWER(username) = LOWER($1)`
	err := r.db.QueryRowContext(ctx, checkQuery, username).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	query := `SELECT CAST(p.id AS text), p.title, p.category, p.score, p.created, p.views, p.upvote_percentage,
    p.type, p.body_text, p.url, 
	CAST(u.id AS text), u.username 
	FROM posts AS p JOIN users u ON u.id = p.author_id 
	WHERE p.author_id = CAST($1 AS int) ORDER BY p.created DESC`
	posts, err := r.getPosts(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	return posts, err
}

func (r *PostRepository) DeletePost(ctx context.Context, postID string) error {
	query := `DELETE FROM posts WHERE id = CAST($1 AS int)`
	result, err := r.db.ExecContext(ctx, query, postID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return ErrInvalidPostID
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrPostNotFound
	}

	return nil
}
