package main

import (
	"log"
	"net/http"
	"redditclone/internal/handler"
	"redditclone/internal/post"
	"strings"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	demoPosts := []post.Post{post.Post{
		ID:       "1",
		Title:    "The Go programming language",
		Category: "programming",
		Type:     "link",
		URL:      "https://go.dev/",
		Author: post.User{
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
			Author: post.User{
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

	postsHandler := handler.NewPostsHandler(demoPosts)
	authHandler := handler.NewAuthHandler()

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

	mux.Handle("POST /api/posts", handler.AuthMiddleware(postsHandler.CreatePost))

	mux.HandleFunc("GET /api/user/{username}", postsHandler.GetUserPosts)

	mux.HandleFunc("POST /api/post/{postId}", handler.AuthMiddleware(postsHandler.CreateComment))

	mux.HandleFunc("GET /api/post/{postId}/upvote", handler.AuthMiddleware(postsHandler.Upvote))

	mux.HandleFunc("GET /api/post/{postId}/downvote", handler.AuthMiddleware(postsHandler.Downvote))

	mux.HandleFunc("GET /api/post/{postId}/unvote", handler.AuthMiddleware(postsHandler.Unvote))

	mux.HandleFunc("DELETE /api/post/{postId}/{commentId}", handler.AuthMiddleware(postsHandler.DeleteComment))

	mux.HandleFunc("DELETE /api/post/{postId}", handler.AuthMiddleware(postsHandler.DeletePost))

	log.Println("starting server at http://localhost:8080")
	err := http.ListenAndServe(":8080", loggingMiddleware(mux))
	if err != nil {
		log.Fatal(err)
	}
}
