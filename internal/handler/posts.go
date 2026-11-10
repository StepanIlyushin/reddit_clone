package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"redditclone/internal/post"
	"sort"
	"sync"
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
	h.mu.Lock()
	defer h.mu.Unlock()

	sort.Slice(h.posts, func(i, j int) bool {
		return h.posts[i].Score > h.posts[j].Score
	})

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(h.posts); err != nil {
		log.Printf("encode posts: %v", err)
	}
}

func (h *PostsHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()

	id := r.PathValue("postId")

	flag := false

	for i := range h.posts {
		if h.posts[i].ID == id {
			flag = true
			h.posts[i].Views++
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(h.posts[i]); err != nil {
				log.Printf("encode post: %v", err)
			}
			return
		}
	}

	if flag == false {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		if err := json.NewEncoder(w).Encode(struct {
			Message string `json:"message"`
		}{
			Message: "post not found",
		}); err != nil {
			log.Printf("write error response: %v", err)
		}
	}
}

func (h *PostsHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	answer := []post.Post{}

	category := r.PathValue("category")

	for i := range h.posts {
		if h.posts[i].Category == category {
			answer = append(answer, h.posts[i])
		}
	}
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(answer); err != nil {
		log.Printf("encode posts: %v", err)
	}
}

func CreatePost(w http.ResponseWriter, r *http.Request) {

}
