package handler

import (
	"errors"
	"log"
	"net/http"
	"redditclone/internal/httputil"
	"redditclone/internal/middleware"
	"redditclone/internal/storage/postgres"
	"redditclone/internal/user"
)

func (h *PostsHandler) vote(w http.ResponseWriter, r *http.Request, voteVal int) {
	user, ok := r.Context().Value(middleware.UserContextKey).(user.User)

	if !ok {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postId")

	updatePost, err := h.repo.AddVote(r.Context(), postID, user.ID, voteVal)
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
		log.Printf("add vote: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, updatePost)
}

func (h *PostsHandler) Upvote(w http.ResponseWriter, r *http.Request) {
	h.vote(w, r, 1)
}

func (h *PostsHandler) Downvote(w http.ResponseWriter, r *http.Request) {
	h.vote(w, r, -1)
}

func (h *PostsHandler) Unvote(w http.ResponseWriter, r *http.Request) {
	h.vote(w, r, 0)
}
