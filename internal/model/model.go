package model

import "time"

type User struct {
	ID           int64 // AUTOINCREMENT
	Email        string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	// Avatar       string
}

type Session struct {
	ID        string //UUID v4 string
	UserID    int64
	Username  string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type AuthUserData struct {
	UserID   int64
	Username string
	SessID   string
}

type ReactionSummary struct {
	Likes    int
	Dislikes int
	Views    int
}

type Post struct {
	ID         *int64
	UserID     *int64
	Username   string
	Title      string
	Slug       string
	Body       string
	CreatedAt  time.Time
	Categories []Category
	Comments   *[]Comment
	Reactions  *[]Reaction
	*User
	*ReactionSummary
}

type Category struct {
	ID   int64
	Name string
	Slug string
}

type Comment struct {
	ID              *int64
	PostId          *int64
	UserID          *int64
	ParentCommentId *int64
	Body            string
	CreatedAt       time.Time
	Comments        *[]Comment
	Reactions       *[]Reaction
	*User
	*ReactionSummary
}

type Reaction struct {
	ID        *int
	UserID    *int
	PostID    *int
	CommentID *int
	Type      string // 'view', 'like', 'dislike'
	CreatedAt time.Time
}

type LoginRequest struct {
	Email    string
	Password string
}
