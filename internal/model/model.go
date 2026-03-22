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
type Post struct {
	ID            int64
	UserID        *int64 // in case if user deleted
	Username      string
	Title         string
	Slug          string
	Body          string
	CreatedAt     time.Time
	ReactionScore int
	Categories    []Category
}

type Category struct {
	ID   int64
	Name string
	Slug string
}

type Comment struct {
	ID              int64
	PostId          int64
	UserID          int64
	Username        string
	ParentCommentId *int64
	Body            string
	CreatedAt       time.Time
	ReactionScore   int
}

type Reaction struct {
	ID         int
	UserID     int
	TargetType string // CHECK(target_type IN ('post', 'comment'))
	TargetId   int
	Value      int // CHECK(value IN (1, -1)) -— 1 = like, -1 = dislike
}

type ReactionSummary struct {
	Upvotes   int
	Downvotes int
}

type PostPage struct {
	Post  Post
	Users []User
}

type LoginRequest struct {
	Email    string
	Password string
}
