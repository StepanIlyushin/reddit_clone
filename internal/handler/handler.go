package handler

import(
	"encoding/json"
	"net/http"
	"sync"
	"log"
	"redditclone/internal/post"
)

type PostsHandler struct {
	mu    sync.RWMutex
	posts []post.Post
}


func NewPostsHandler(initialPosts []post.Post) *PostsHandler {
	return &PostsHandler{
		posts: initialPosts,
	}
}

func (h *PostsHandler) List(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(h.posts); err != nil {
		log.Printf("encode posts: %v", err)
	}
}
