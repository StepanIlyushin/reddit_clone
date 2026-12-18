package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"redditclone/internal/httputil"
	"redditclone/internal/middleware"
	"redditclone/internal/storage/postgres"
	"redditclone/internal/user"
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
	updatePost, err := h.repo.CreateComment(r.Context(), postID, curUser.ID, request.Comment)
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
		log.Printf("create comment: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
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

	p, err := h.repo.GetPostByID(r.Context(), postID)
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
		log.Printf("delete comment: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	var (
		flagComment   bool
		flagForbidden bool
	)

	for _, c := range p.Comments {
		if c.ID == commentID {
			flagComment = true
			if user.Admin || p.Author.ID == user.ID || c.Author.ID == user.ID {
				break
			} else {
				flagForbidden = true
				break
			}
		}
	}

	if flagComment == false {
		httputil.WriteJSON(w, http.StatusNotFound, map[string]string{"message": "comment not found"})
		return
	}
	if flagForbidden {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	updatePost, err := h.repo.DeleteComment(r.Context(), postID, commentID)
	if err != nil {
		if errors.Is(err, postgres.ErrInvalidPostID) {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"message": "invalid post id",
			})
			return
		} else if errors.Is(err, postgres.ErrCommentNotFound) {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]string{
				"message": "comment not found",
			})
			return
		} else if errors.Is(err, postgres.ErrPostNotFound) {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]string{
				"message": "post not found",
			})
			return
		}
		log.Printf("delete comment: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, updatePost)
}
