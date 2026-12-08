package post

import (
	"redditclone/internal/user"
	"time"
)

type Comment struct {
	ID      string    `json:"id"`
	Author  user.User `json:"author"`
	Body    string    `json:"body"`
	Created time.Time `json:"created"`
}

type Vote struct {
	User string `json:"user"`
	Vote int    `json:"vote"`
}

type Post struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Category         string    `json:"category"`
	Author           user.User `json:"author"`
	Score            int       `json:"score"`
	Votes            []Vote    `json:"votes"`
	Comments         []Comment `json:"comments"`
	Created          time.Time `json:"created"`
	Views            int       `json:"views"`
	UpvotePercentage int       `json:"upvotePercentage"`
	Type             string    `json:"type"`
	Text             string    `json:"text"`
	URL              string    `json:"url"`
}
