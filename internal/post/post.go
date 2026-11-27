package post

import "time"

type Comment struct {
	ID      string    `json:"id"`
	Author  User      `json:"author"`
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
	Author           User      `json:"author"`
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

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
}
