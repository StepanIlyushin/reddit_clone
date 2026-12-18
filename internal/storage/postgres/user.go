package postgres

import (
	"context"
	"database/sql"
	"errors"
	"redditclone/internal/user"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, username string, passwordHash []byte) (user.User, error) {
	query := `INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING CAST(id AS text), username, admin`
	var u user.User
	result := r.db.QueryRowContext(ctx, query, username, passwordHash)
	err := result.Scan(&u.ID, &u.Username, &u.Admin)
	if err != nil {
		var pgErr *pgconn.PgError
		// code 23505 - unique_violation
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return user.User{}, ErrUserAlreadyExists
		}
		return user.User{}, err
	}

	return u, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (user.User, []byte, error) {
	query := `SELECT CAST(id AS text), username, admin, password_hash FROM users WHERE LOWER(username) = LOWER($1)`
	var (
		u        user.User
		password []byte
	)
	result := r.db.QueryRowContext(ctx, query, username)
	err := result.Scan(&u.ID, &u.Username, &u.Admin, &password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user.User{}, nil, ErrUserNotFound
		}
		return user.User{}, nil, err
	}

	return u, password, nil
}
