package handler

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"redditclone/internal/httputil"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"strconv"
	"time"
	"unicode/utf8"
)

type CreateCommentRequest struct {
	Comment string `json:"comment"`
}

func (h *PostsHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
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

	var request *CreateCommentRequest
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

	lenOfStr := utf8.RuneCountInString(request.Comment)

	if lenOfStr < 1 || lenOfStr > 2000 {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "comment",
			Msg:      "must be between 1 and 2000 characters",
		})
	}

	if len(validationErrors) > 0 {
		httputil.WriteJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": validationErrors,
		})
		return
	}
	postID := r.PathValue("postId")
	flag := false
	var updatePost post.Post
	h.mu.Lock()
	for i := range h.posts {
		if h.posts[i].ID == postID {
			h.posts[i].Comments = append(h.posts[i].Comments,
				post.Comment{
					ID: strconv.Itoa(h.nextCommentID),
					Author: user.User{
						ID:       curUser.ID,
						Username: curUser.Username,
					},
					Body:    request.Comment,
					Created: time.Now(),
				})
			h.nextCommentID++
			updatePost = h.posts[i]
			flag = true
			break
		}
	}
	h.mu.Unlock()
	if flag == false {
		httputil.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, updatePost)
}

func (h *PostsHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(user.User)

	if !ok {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postId")
	commentID := r.PathValue("commentId")
	var (
		flagPost      bool
		flagComment   bool
		flagForbidden bool
		updatePost    post.Post
	)
	h.mu.Lock()
	for i := range h.posts {
		if h.posts[i].ID == postID {
			flagPost = true
			for j := range h.posts[i].Comments {
				if h.posts[i].Comments[j].ID == commentID {
					flagComment = true
					if user.Admin || h.posts[i].Author.ID == user.ID || h.posts[i].Comments[j].Author.ID == user.ID {
						h.posts[i].Comments = append(h.posts[i].Comments[:j], h.posts[i].Comments[j+1:]...)
						updatePost = h.posts[i]
					} else {
						flagForbidden = true
					}
					break
				}
			}
			break
		}
	}
	h.mu.Unlock()
	if flagPost == false {
		httputil.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
		return
	}
	if flagComment == false {
		httputil.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "comment not found"})
		return
	}
	if flagForbidden {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, updatePost)
}
