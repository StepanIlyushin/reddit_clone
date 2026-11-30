package handler

import (
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"redditclone/internal/httputil"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var postsCreatedTotal = promauto.NewCounter(prometheus.CounterOpts{
	Name: "redditclone_posts",
	Help: "Total number of created posts",
})

type PostsHandler struct {
	mu            sync.RWMutex
	posts         []post.Post
	nextPostID    int
	nextCommentID int
}

type CreatePostRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Type     string `json:"type"`
	URL      string `json:"url"`
	Text     string `json:"text"`
}

func NewPostsHandler(initialPosts []post.Post) *PostsHandler {
	return &PostsHandler{
		posts:         initialPosts,
		nextPostID:    len(initialPosts) + 1,
		nextCommentID: 1,
	}
}

func (h *PostsHandler) List(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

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

func (h *PostsHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	curUser, ok := r.Context().Value(middleware.UserContextKey).(user.User)

	if !ok {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	var request *CreatePostRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))

	if err := decoder.Decode(&request); err != nil || request == nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var validationErrors []ValidationError

	if len(request.Category) < 1 {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "category",
			Msg:      "must be more than 0",
		})
	}

	if len(request.Title) < 1 || len(request.Title) > 100 {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "title",
			Msg:      "must be between 1 and 100 characters",
		})
	}

	if request.Type != "text" && request.Type != "link" {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "type",
			Msg:      "must be 'text' or 'link'",
		})
	} else {
		if request.Type == "text" && request.Text == "" {
			validationErrors = append(validationErrors, ValidationError{
				Location: "body",
				Param:    "text",
				Msg:      "is required for text post",
			})
		}
		if request.Type == "link" {
			if request.URL == "" {
				validationErrors = append(validationErrors, ValidationError{
					Location: "body",
					Param:    "url",
					Msg:      "is required for link post",
				})
			} else {
				_, err := url.ParseRequestURI(request.URL)
				if err != nil {
					validationErrors = append(validationErrors, ValidationError{
						Location: "body",
						Param:    "url",
						Msg:      "must be a valid URL",
					})
				}
			}
		}
	}

	if len(validationErrors) > 0 {
		httputil.WriteJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": validationErrors,
		})
		return
	}

	newPost := &post.Post{
		Title:    request.Title,
		Category: request.Category,
		Type:     request.Type,
		Author: user.User{
			ID:       curUser.ID,
			Username: curUser.Username,
		},
		Score: 1,
		Votes: []post.Vote{
			{
				User: curUser.ID,
				Vote: 1,
			},
		},
		Comments:         []post.Comment{},
		Created:          time.Now(),
		Views:            0,
		UpvotePercentage: 100,
	}

	if request.Type == "text" {
		newPost.Text = request.Text
	} else if request.Type == "link" {
		newPost.URL = request.URL
	}
	h.mu.Lock()
	newID := strconv.Itoa(h.nextPostID)
	h.nextPostID++
	newPost.ID = newID
	h.posts = append(h.posts, *newPost)
	h.mu.Unlock()

	postsCreatedTotal.Inc()

	httputil.WriteJSON(w, http.StatusCreated, newPost)
}

func (h *PostsHandler) GetUserPosts(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	userPosts := []post.Post{}
	h.mu.RLock()
	for i := range h.posts {
		if h.posts[i].Author.Username == username {
			userPosts = append(userPosts, h.posts[i])
		}
	}
	h.mu.RUnlock()
	sort.Slice(userPosts, func(i, j int) bool {
		if userPosts[i].Created.Compare(userPosts[j].Created) == 1 {
			return true
		}
		return false
	})
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(userPosts); err != nil {
		log.Printf("encode user posts: %v", err)
	}
}

func (h *PostsHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(user.User)

	if !ok {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postId")

	var (
		flagPost      bool
		flagForbidden bool
	)

	h.mu.Lock()
	for i := range h.posts {
		if h.posts[i].ID == postID {
			flagPost = true
			if h.posts[i].Author.ID == user.ID || user.Admin {
				h.posts = append(h.posts[:i], h.posts[i+1:]...)
			} else {
				flagForbidden = true
			}
			break
		}
	}
	h.mu.Unlock()

	if flagPost == false {
		httputil.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
		return
	}
	if flagForbidden {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "success"})
}
