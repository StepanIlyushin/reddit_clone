package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"redditclone/internal/httputil"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/storage/postgres"
	"redditclone/internal/user"
	"regexp"
	"time"
)

type PostsHandler struct {
	repo *postgres.PostRepository
}

type CreatePostRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Type     string `json:"type"`
	URL      string `json:"url"`
	Text     string `json:"text"`
}

func NewPostsHandler(postRepo *postgres.PostRepository) *PostsHandler {
	return &PostsHandler{
		repo: postRepo,
	}
}

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

func (h *PostsHandler) List(w http.ResponseWriter, r *http.Request) {
	posts, err := h.repo.List(r.Context())
	if err != nil {
		log.Printf("list posts: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostsHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("postId")

	p, err := h.repo.GetPostAndIncrementViews(r.Context(), id)

	if err != nil {
		if errors.Is(err, postgres.ErrInvalidPostID) {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"message": "invalid post id",
			})
			return
		} else if errors.Is(err, postgres.ErrPostNotFound) {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]string{
				"message": "post not found",
			})
			return
		}
		log.Printf("get post: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, p)
}

func (h *PostsHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
	category := r.PathValue("category")

	answer, err := h.repo.GetPostsByCategory(r.Context(), category)

	if err != nil {
		log.Printf("list posts: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, answer)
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
	newPostDB, err := h.repo.CreatePost(r.Context(), *newPost)

	if err != nil {
		log.Printf("list posts: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, newPostDB)
}

func (h *PostsHandler) GetUserPosts(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if !usernameRegex.MatchString(username) {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"message": "bad request",
		})
		return
	}
	userPosts, err := h.repo.GetPostsByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]string{
				"message": "user not found",
			})
			return
		}
		log.Printf("user posts: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, userPosts)
}

func (h *PostsHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	u, ok := r.Context().Value(middleware.UserContextKey).(user.User)

	if !ok {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postId")

	post, err := h.repo.GetPostByID(r.Context(), postID)
	if err != nil {
		if errors.Is(err, postgres.ErrInvalidPostID) {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"message": "invalid post id",
			})
			return
		} else if errors.Is(err, postgres.ErrPostNotFound) {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]string{
				"message": "post not found",
			})
			return
		}
		log.Printf("get post: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	if post.Author.ID != u.ID && !u.Admin {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	err = h.repo.DeletePost(r.Context(), postID)

	if err != nil {
		if errors.Is(err, postgres.ErrPostNotFound) {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]string{
				"message": "post not found",
			})
			return
		}
		log.Printf("get post: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "success"})
}
