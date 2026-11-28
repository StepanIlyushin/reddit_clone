package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"redditclone/internal/middleware"
	"redditclone/internal/user"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TestCase struct {
	name       string
	request    CreatePostRequest
	token      string
	StatusCode int
}

var (
	testSecret = []byte("test-secret")
)

func generateToken(t *testing.T, expired bool) string {
	now := time.Now()
	exp := now.Add(7 * 24 * time.Hour)
	if expired {
		exp = now.Add(-time.Hour)
	}
	claims := &user.SessionClaims{
		User: user.User{ID: "1", Username: "testuser"},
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
	h := NewPostsHandler(nil)
	validToken := generateToken(t, false)
	expiredToken := generateToken(t, true)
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
