package model

import (
	"errors"
	"html/template"
	"time"
)

var (
	ErrInvalidCreds          = errors.New("invalid credentials")
	ErrInvalidEmailFormat    = errors.New("invalid email format")
	ErrInvalidUsernameFormat = errors.New("invalid username format")
	ErrInvalidPassFormat     = errors.New("invalid password format")
	ErrUsernameIsTaken       = errors.New("username is taken")
	ErrEmailIsTaken          = errors.New("email is taken")
	ErrUserNotFound          = errors.New("user not found")
	ErrSessionNotFound       = errors.New("session not found")
	ErrInvalidSession        = errors.New("invalid or expired session")
	PostTitleExistsError     = errors.New("a post with the same title already exists")
)

type User struct {
	ID           int64 // AUTOINCREMENT
	Email        string
	Username     string
	About        template.HTML
	ProfileEmoji string
	PasswordHash string
	CreatedAt    time.Time
	// Avatar       string
}

type Profile struct {
	User          User
	Slug          string
	CommentsCount int
	PostCount     int
}

type Session struct {
	ID        string //UUID v4 string
	UserID    int64
	Username  string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type AuthUser struct {
	UserID      int64
	Username    string
	ProfileSlug string
	SessID      string
}

type ReactionSummary struct {
	Likes         int
	Dislikes      int
	Views         int
	CommentsCount int
}

// A structure to use for basic post filtering.
type PostFilter struct {
	// Filter posts by a specific post ID
	ID *int64

	// Filter posts by slug
	Slug *string

	// Filter posts by a specific user ID
	UserID *int64

	// Filter posts that have been liked by a specific user ID
	OnlyLikedByUserID *int64

	// Filter posts by a specific category
	Category *string

	// String query to search for in the post title or body
	Query *string

	// Fetch all related data for the post: categories, comments, reactions, and user information.
	// If any of the other Include* fields are explicitly set to false, they will be excluded even if IncludeRelated is true.
	IncludeRelated *bool

	// Fetch related categories
	IncludeCategories *bool

	// Fetch related comments
	IncludeComments *bool

	// Fetch related reactions
	IncludeReactions *bool

	// Fetch related author information
	IncludeAuthor *bool

	// Calculate reaction summary
	IncludeReactionSummary *bool
}

func (pf *PostFilter) ShouldIncludeCategories() bool {
	return pf.IncludeCategories != nil && *pf.IncludeCategories || (pf.IncludeRelated != nil && *pf.IncludeRelated && (pf.IncludeCategories == nil || *pf.IncludeCategories))
}

func (pf *PostFilter) ShouldIncludeComments() bool {
	return pf.IncludeComments != nil && *pf.IncludeComments || (pf.IncludeRelated != nil && *pf.IncludeRelated && (pf.IncludeComments == nil || *pf.IncludeComments))
}

func (pf *PostFilter) ShouldIncludeReactions() bool {
	return pf.IncludeReactions != nil && *pf.IncludeReactions || (pf.IncludeRelated != nil && *pf.IncludeRelated && (pf.IncludeReactions == nil || *pf.IncludeReactions))
}

func (pf *PostFilter) ShouldIncludeAuthor() bool {
	return pf.IncludeAuthor != nil && *pf.IncludeAuthor || (pf.IncludeRelated != nil && *pf.IncludeRelated && (pf.IncludeAuthor == nil || *pf.IncludeAuthor))
}

func (pf *PostFilter) ShouldIncludeReactionSummary() bool {
	return pf.IncludeReactionSummary != nil && *pf.IncludeReactionSummary || (pf.IncludeRelated != nil && *pf.IncludeRelated && (pf.IncludeReactionSummary == nil || *pf.IncludeReactionSummary))
}

type Post struct {
	ID                    *int64
	UserID                *int64
	Username              string
	Title                 string
	Slug                  string
	Body                  string
	CreatedAt             time.Time
	Categories            *[]Category
	Comments              *[]Comment
	Reactions             *[]Reaction
	Author                *User
	CurrentUserReaction   string
	HasCurrentUserComment bool
	*ReactionSummary
}

type Category struct {
	ID   int64
	Name string
	Slug string
}

type CommentFilter struct {
	// Comments for a specific post ID
	PostID *int64

	// Comments about specific posts
	PostIDs *[]int64

	// Comments by a specific user ID
	UserID *int64
}

type Comment struct {
	ID                  *int64
	PostID              *int64
	AuthorID            *int64
	ParentCommentID     *int64
	Body                string
	CreatedAt           time.Time
	Comments            *[]Comment
	Reactions           *[]Reaction
	Author              *User
	CanDelete           bool
	CurrentUserReaction string
	HasCurrentUserReply bool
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

var (
	UsersColumns      = []string{"id", "email", "username", "created_at"}
	SessionsColumns   = []string{"id", "user_id", "expires_at", "created_at"}
	PostsColumns      = []string{"id", "author_id", "title", "slug", "body", "created_at"}
	CategoriesColumns = []string{"id", "name", "slug"}
	CommentsColumns   = []string{"id", "post_id", "author_id", "parent_comment_id", "body", "created_at"}
	ReactionsColumns  = []string{"id", "user_id", "post_id", "comment_id", "type", "created_at"}
)
