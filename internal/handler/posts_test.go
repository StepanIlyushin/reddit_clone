package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"redditclone/internal/middleware"
	"redditclone/internal/storage/postgres"
	"redditclone/internal/user"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type TestCase struct {
	name       string
	request    CreatePostRequest
	token      string
	StatusCode int
}

var testSecret = []byte("test-secret")

func setupTestDB(t *testing.T) (*sql.DB, user.User) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping test db: %v", err)
	}

	_, err = db.ExecContext(ctx, `DROP TABLE IF EXISTS comments, votes, posts, users CASCADE`)
	if err != nil {
		t.Fatalf("drop tables: %v", err)
	}

	schemaPath := filepath.Join("..", "..", "migrations", "00001_init.sql")
	schemaSQL, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	_, err = db.ExecContext(ctx, string(schemaSQL))
	if err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	// Добавляем тестового пользователя, чтобы проходил posts.author_id -> users.id
	userRepo := postgres.NewUserRepository(db)
	u, err := userRepo.Create(ctx, "testuser", []byte("hashed-password"))
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}

	return db, u
}

func generateToken(t *testing.T, u user.User, expired bool) string {
	now := time.Now()
	exp := now.Add(7 * 24 * time.Hour)
	if expired {
		exp = now.Add(-time.Hour)
	}
	claims := &user.SessionClaims{
		User: u,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(testSecret)
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}
	return "Bearer " + tokenString
}

func TestCreatePost(t *testing.T) {
	db, testUser := setupTestDB(t)
	postRepo := postgres.NewPostRepository(db)
	h := NewPostsHandler(postRepo)

	validToken := generateToken(t, testUser, false)
	expiredToken := generateToken(t, testUser, true)
	cases := []TestCase{
		TestCase{
			name: "success text post",
			request: CreatePostRequest{
				Title:    "Python",
				Category: "programming",
				Type:     "text",
				URL:      "",
				Text:     "Hello world",
			},
			token:      validToken,
			StatusCode: http.StatusCreated,
		},
		TestCase{
			name: "fail text post without token",
			request: CreatePostRequest{
				Title:    "Fake",
				Category: "Sport",
				Type:     "text",
				Text:     "fake post",
			},
			token:      "",
			StatusCode: http.StatusUnauthorized,
		},
		TestCase{
			name: "fail text post with expired token",
			request: CreatePostRequest{
				Title:    "Late",
				Category: "Sport",
				Type:     "text",
				Text:     "late post",
			},
			token:      expiredToken,
			StatusCode: http.StatusUnauthorized,
		},
	}
	for caseNum, item := range cases {
		bodyBytes, _ := json.Marshal(item.request)
		url := "http://localhost:8080/api/posts"
		req := httptest.NewRequest("POST", url, bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		if item.token != "" {
			req.Header.Set("Authorization", item.token)
		}
		w := httptest.NewRecorder()
		protectedHandler := middleware.AuthMiddleware(testSecret, http.HandlerFunc(h.CreatePost))
		protectedHandler.ServeHTTP(w, req)
		if w.Code != item.StatusCode {
			t.Errorf("[%d] expected status %d, got %d", caseNum, item.StatusCode, w.Code)
		}
	}
}
