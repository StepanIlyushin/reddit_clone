package handler

import (
	"net/http"
	"redditclone/internal/post"
)

func (h *PostsHandler) vote(w http.ResponseWriter, r *http.Request, voteVal int) {
	user, ok := r.Context().Value(userContextKey).(User)

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "unauthorized",
		})
		return
	}

	postID := r.PathValue("postId")

	var (
		updatePost post.Post
		flagPost   bool
	)
	h.mu.Lock()
	for i := range h.posts {
		if h.posts[i].ID == postID {
			flagPost = true
			voted := false
			if voteVal == 0 {
				for j := range h.posts[i].Votes {
					if h.posts[i].Votes[j].User == user.ID {
						h.posts[i].Votes = append(h.posts[i].Votes[:j], h.posts[i].Votes[j+1:]...)
						break
					}
				}
			} else {
				voted = false
				for j := range h.posts[i].Votes {
					if h.posts[i].Votes[j].User == user.ID {
						h.posts[i].Votes[j].Vote = voteVal
						voted = true
						break
					}
				}
				if !voted {
					h.posts[i].Votes = append(h.posts[i].Votes, post.Vote{
						User: user.ID,
						Vote: voteVal,
					})
				}
			}

			sum := 0
			countOfUpvote := 0
			countOfVotes := len(h.posts[i].Votes)
			for j := range h.posts[i].Votes {
				sum += h.posts[i].Votes[j].Vote
				if h.posts[i].Votes[j].Vote == 1 {
					countOfUpvote++
				}
			}
			h.posts[i].Score = sum
			if countOfVotes == 0 {
				h.posts[i].UpvotePercentage = 0
			} else {
				h.posts[i].UpvotePercentage = 100 * countOfUpvote / countOfVotes
			}
			updatePost = h.posts[i]
			break
		}
	}

	h.mu.Unlock()
	if flagPost == false {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
		return
	}

	writeJSON(w, http.StatusOK, updatePost)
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
