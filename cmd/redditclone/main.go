package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"redditclone/internal/handler"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/storage/postgres"
	"redditclone/internal/user"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("FATAL ERROR: JWT_SECRET environment variable is not set")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("FATAL ERROR: DATABASE_URL environment variable is not set")
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("unable to open b: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("unable to ping db: %v", err)
	}

	userRepo := postgres.NewUserRepository(db)
	postRepo := postgres.NewPostRepository(db)

	jwtSecret := []byte(secret)
	demoPosts := []post.Post{post.Post{
		ID:       "1",
		Title:    "The Go programming language",
		Category: "programming",
		Type:     "link",
		URL:      "https://go.dev/",
		Author: user.User{
			ID:       "507f1f77bcf86cd799439011",
			Username: "alice",
		},
		Score: 1,
		Votes: []post.Vote{
			{
				User: "507f1f77bcf86cd799439011",
				Vote: 1,
			},
		},
		Comments:         []post.Comment{},
		Created:          time.Now(),
		Views:            0,
		UpvotePercentage: 100,
	},
		post.Post{
			ID:       "2",
			Title:    "Billie Jean is not my lover",
			Category: "music",
			Type:     "text",
			Text:     "She's just a girl who claims that I am the one, but the kid is not my son.",
			Author: user.User{
				ID:       "507f1f77bcf86cd799439014",
				Username: "bob",
			},
			Score: 1,
			Votes: []post.Vote{
				{
					User: "507f1f77bcf86cd799439014",
					Vote: 1,
				},
			},
			Comments:         []post.Comment{},
			Created:          time.Now(),
			Views:            0,
			UpvotePercentage: 100,
		}}

	postsHandler := handler.NewPostsHandler(postRepo, demoPosts)
	authHandler := handler.NewAuthHandler(userRepo, jwtSecret)

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/favicon.ico")
	})
	mux.HandleFunc("GET /manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/manifest.json")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
			return
		}
		http.ServeFile(w, r, "./static/html/index.html")
	})
	mux.HandleFunc("GET /api/posts/", postsHandler.List)
	mux.HandleFunc("GET /api/post/{postId}", postsHandler.GetPost)

	mux.HandleFunc("GET /api/posts/{category}", postsHandler.GetCategory)

	mux.HandleFunc("POST /api/register", authHandler.Register)

	mux.HandleFunc("POST /api/login", authHandler.Login)

	mux.Handle("POST /api/posts", middleware.AuthMiddleware(jwtSecret, postsHandler.CreatePost))

	mux.HandleFunc("GET /api/user/{username}", postsHandler.GetUserPosts)

	mux.HandleFunc("POST /api/post/{postId}", middleware.AuthMiddleware(jwtSecret, postsHandler.CreateComment))

	mux.HandleFunc("GET /api/post/{postId}/upvote", middleware.AuthMiddleware(jwtSecret, postsHandler.Upvote))

	mux.HandleFunc("GET /api/post/{postId}/downvote", middleware.AuthMiddleware(jwtSecret, postsHandler.Downvote))

	mux.HandleFunc("GET /api/post/{postId}/unvote", middleware.AuthMiddleware(jwtSecret, postsHandler.Unvote))

	mux.HandleFunc("DELETE /api/post/{postId}/{commentId}", middleware.AuthMiddleware(jwtSecret, postsHandler.DeleteComment))

	mux.HandleFunc("DELETE /api/post/{postId}", middleware.AuthMiddleware(jwtSecret, postsHandler.DeletePost))

	log.Println("starting server at http://localhost:8080")
	err = http.ListenAndServe(":8080", middleware.LoggingMiddleware(mux))
	if err != nil {
		log.Fatal(err)
	}
}
