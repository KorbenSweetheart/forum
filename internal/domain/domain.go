package domain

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
	ExpiresAt time.Time
	CreatedAt time.Time
}
type Post struct {
	ID         int64
	UserID     *int64
	Title      string
	Body       string
	CreatedAt  time.Time
	Categories []Category
}

type Category struct {
	ID   int64
	Name string
	Slug string
}

// Depth-2 enforcement is the responsibility of the service layer, not a DB constraint,
// because SQLite lacks a direct CHECK for recursive depth.
//
// A depth-1 comment has parent_comment_id = NULL;
// a depth-2 comment has a parent_comment_id that itself has parent_comment_id = NULL.

type Comment struct {
	ID              int64
	PostId          int64
	UserID          int64
	ParentCommentId *int64
	Body            string
	CreatedAt       time.Time
}

type Reaction struct {
	ID         int
	UserID     int
	TargetType string // CHECK(target_type IN ('post', 'comment'))
	TargetId   int
	Value      int // CHECK(value IN (1, -1)) — 1 = like, -1 = dislike
}
