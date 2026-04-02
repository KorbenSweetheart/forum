package forum

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/storage/sqlite"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrCommentDepth     = errors.New("cannot reply to a depth-2 comment")
	ErrCommentParent    = errors.New("invalid parent comment")
	ErrNotCommentAuthor = errors.New("user is not the author of the comment")
	ErrInvalidReaction  = errors.New("invalid reaction type")
	ErrPostNotFound     = errors.New("post not found")
	ErrCommentNotFound  = errors.New("comment not found")
)

var (
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

type Forum struct {
	storage *sqlite.Storage
	log     *slog.Logger
}

func New(s *sqlite.Storage, log *slog.Logger) *Forum {
	return &Forum{
		storage: s,
		log:     log,
	}
}

// GeneratePasswordHash generates bcrypt hash based on the provided password.
func (f *Forum) GeneratePasswordHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 9) // Rounds (Cost Factor): 9
	if err != nil {
		return "", fmt.Errorf("failed to generate hash from password: %w", err)
	}
	return string(hash), nil
}

// Register creates a user profile, adds a record to the db table, prepopulates the ID, and returns it to the caller.
func (f *Forum) Register(ctx context.Context, username, email, pw string) (model.User, error) {
	const op = "forum.Register"
	log := f.log.With(slog.String("op", op))

	if err := validateRegistrationInput(username, email, pw); err != nil {
		log.Debug("invalid registration input")
		return model.User{}, err
	}

	// select query to db to check if username and email are present, if so, collect errors.
	if err := f.storage.ValidateUsernameAndEmail(ctx, username, email); err != nil {
		log.Debug("username or email already taken")
		return model.User{}, err
	}

	hash, err := f.GeneratePasswordHash(pw)
	if err != nil {
		return model.User{}, fmt.Errorf("failed to generate hash from password: %w", err)
	}

	u := &model.User{
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
	}
	// email, username, password_hash
	log.Info("registering user")

	// Note: User ID prepopulated from the db with LastInsertId() func.
	if err := f.storage.CreateUser(ctx, u); err != nil {
		return model.User{}, fmt.Errorf("failed to create user: %w", err)
	}

	log.Info("user registered successfully")

	return *u, nil
}

// validateRegistrationInput is a helper function that validates the registration input data.
func validateRegistrationInput(username, email, pw string) error {
	var errs []error

	if !usernameRegex.MatchString(username) {
		errs = append(errs, model.ErrInvalidUsernameFormat)
	}

	email = strings.ToLower(strings.TrimSpace(email))
	if !emailRegex.MatchString(email) {
		errs = append(errs, model.ErrInvalidEmailFormat)
	}

	if len(pw) < 8 {
		errs = append(errs, model.ErrInvalidPassFormat)
	}

	return errors.Join(errs...)
}

// Login creates a session if credentials are valid and returns a session data, username back to the caller.
func (f *Forum) Login(ctx context.Context, email, pw string) (model.Session, error) {
	const op = "forum.Login"
	log := f.log.With(slog.String("op", op))

	log.Info("starting login")

	email = strings.ToLower(strings.TrimSpace(email))

	user, err := f.storage.UserByEmail(ctx, email)
	if err != nil {
		log.Debug("login failed", "email", email, "error", err)
		return model.Session{}, model.ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(pw)); err != nil {
		log.Debug("login failed", "email", email, "error", err)
		return model.Session{}, model.ErrInvalidCreds
	}

	log.Info("creating session UUID")

	uuid, err := uuid.NewV7()
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to create UUID: %w", err)
	}

	sess := &model.Session{
		ID:       uuid.String(), // func Parse(s string) (UUID, error) to parse back to uuid
		UserID:   user.ID,
		Username: user.Username,
	}

	if err := f.storage.CreateSession(ctx, *sess); err != nil {
		return model.Session{}, fmt.Errorf("failed to create session record: %w", err)
	}

	log.Info("session created successfully")

	log.Info("login completed successfully")

	return *sess, nil
}

// Logout deletes the session from the storage.
func (f *Forum) Logout(ctx context.Context, UUID string) error {
	const op = "forum.Logout"
	log := f.log.With(slog.String("op", op))

	log.Info("starting logout")

	// using UUID delete the session record from the table
	err := f.storage.DeleteSession(ctx, UUID)
	if err != nil {
		if errors.Is(err, model.ErrSessionNotFound) {
			return fmt.Errorf("failed to delete session: %w", err)
		}
		return fmt.Errorf("unexpected error: %w", err)
	}

	log.Info("logout completed successfully")

	return nil
}

// ValidateSession checks the session UUID and returns the UserID if the session is valid.
func (f *Forum) ValidateSession(ctx context.Context, sessID string) (int64, string, error) {
	const op = "forum.ValidateSession"
	log := f.log.With(slog.String("op", op))

	// get session by UUID string
	sess, err := f.storage.SessionByID(ctx, sessID)
	if err != nil {
		if errors.Is(err, model.ErrSessionNotFound) {
			return 0, "", model.ErrInvalidSession
		}
		return 0, "", fmt.Errorf("failed to get session record: %w", err)
	}

	if time.Now().UTC().After(sess.ExpiresAt) {
		log.Info("deleting expired session")
		err := f.storage.DeleteSession(ctx, sessID)
		if err != nil && !errors.Is(err, model.ErrSessionNotFound) {
			return 0, "", fmt.Errorf("failed to delete expired session: %w", err)
		}
		return 0, "", model.ErrInvalidSession
	}
	return sess.UserID, sess.Username, nil
}

func validateUsernameRegex(username string) bool {
	return usernameRegex.MatchString(username)
}

var nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9-]+`)

func generateSlug(title string) string {
	// Convert to lowercase
	slug := strings.ToLower(title)

	// Replace spaces and underscores with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")

	// Remove all non-alphanumeric characters except hyphens
	slug = nonAlphanumericRegex.ReplaceAllString(slug, "")

	// Trim leading and trailing hyphens
	slug = strings.Trim(slug, "-")

	return slug
}

func (f *Forum) GetPostFilter(r *http.Request) *model.PostFilter {
	// Example1: /?q=search+term&category=tech&posts=all
	// Example2: /?q=search+term&category=tech&posts=my-posts
	// Example3: /?q=search+term&category=tech&posts=liked

	filter := &model.PostFilter{}
	q := r.URL.Query()

	if query := strings.TrimSpace(q.Get("q")); query != "" {
		filter.Query = &query
	}

	if category := strings.TrimSpace(q.Get("category")); category != "" {
		filter.Category = &category
	}

	if user, ok := middleware.GetUser(r.Context()); ok {
		listType := strings.TrimSpace(q.Get("posts"))
		switch listType {
		case "my-posts":
			filter.UserID = &user.UserID
		case "liked":
			filter.OnlyLikedByUserID = &user.UserID
		}
	}

	return filter
}

func (f *Forum) CreatePost(ctx context.Context, title string, body string, userId int64, categories []int64) (model.Post, error) {
	const op = "forum.CreatePost"
	log := f.log.With(slog.String("op", op))

	log.Debug("creating post", "title", title, "body", body, "userId", userId, "categories", categories)

	cats := make([]model.Category, 0, len(categories))
	for _, catID := range categories {
		cats = append(cats, model.Category{ID: catID})
	}

	log.Debug("Shell categories built", "cats", cats)

	post := model.Post{
		Title:      title,
		Body:       body,
		UserID:     &userId,
		Slug:       generateSlug(title),
		Categories: &cats,
	}

	log.Debug("creating post", "post", post)

	sp, err := f.storage.CreatePost(ctx, post)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to create post: %w", err)
	}

	log.Debug("post created successfully", "post", sp)

	return sp, nil
}

func (f *Forum) RetrievePost(ctx context.Context, id *int64, slug *string, includeRelated *bool) (model.Post, error) {
	post, err := f.storage.RetrievePost(ctx, id, slug, includeRelated)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to get post: %w", err)
	}
	return post, nil
}

func (f *Forum) DeletePost(ctx context.Context, id int64) error {
	err := f.storage.DeletePost(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	return nil
}

func (f *Forum) UserProfile(ctx context.Context, slug string) (model.Profile, error) {
	const op = "forum.Profile"
	log := slog.With(slog.String("op", op))

	username := strings.ToUpper(string(slug[0])) + slug[1:]
	user, err := f.storage.UserByUsername(ctx, username)
	if err != nil {
		return model.Profile{}, fmt.Errorf("failed to get user profile: %w", err)
	}

	commentsCount, err := f.storage.CountCommentsByUser(ctx, user.ID)
	if err != nil {
		return model.Profile{}, fmt.Errorf("failed to count user comments: %w", err)
	}

	filter := &model.PostFilter{
		UserID: &user.ID,
	}

	posts, err := f.storage.ListPosts(ctx, filter)
	if err != nil {
		return model.Profile{}, fmt.Errorf("failed to get all posts: %w", err)
	}

	profile := model.Profile{
		User:          user,
		Slug:          slug,
		CommentsCount: commentsCount,
		PostCount:     len(posts),
	}

	log.Debug("user profile retrieved successfully ", slog.String("name", username))

	return profile, nil
}

func (f *Forum) UpdateUserAbout(ctx context.Context, userID int64, about string) error {
	if err := f.storage.UpdateUserAbout(ctx, userID, strings.TrimSpace(about)); err != nil {
		return fmt.Errorf("failed to update user about: %w", err)
	}
	return nil
}

var allowedProfileEmojis = map[string]struct{}{
	"👑":  {},
	"🦁":  {},
	"📚":  {},
	"✍️": {},
	"🔥":  {},
	"🌞":  {},
	"⭐":  {},
	"🪶":  {},
}

func (f *Forum) UpdateUserProfileEmoji(ctx context.Context, id int64, emoji string) error {
	if _, ok := allowedProfileEmojis[emoji]; !ok {
		return fmt.Errorf("invalid profile emoji")
	}
	if err := f.storage.UpdateUserProfileEmoji(ctx, id, emoji); err != nil {
		return fmt.Errorf("failed to update user profile emoji: %w", err)
	}
	return nil
}

func (f *Forum) PostReactionByUser(ctx context.Context, userID, postID int64) (string, error) {
	reaction, err := f.storage.PostReactionByUser(ctx, userID, postID)
	if err != nil {
		return "", fmt.Errorf("failed to get user post reaction: %w", err)
	}
	return reaction, nil
}

func (f *Forum) CommentReactionByUser(ctx context.Context, userID, commentID int64) (string, error) {
	reaction, err := f.storage.CommentReactionByUser(ctx, userID, commentID)
	if err != nil {
		return "", fmt.Errorf("failed to get user comment reaction: %w", err)
	}
	return reaction, nil
}

func (f *Forum) UpdatePost(ctx context.Context, id int64, title string, body string, categories []int64) (model.Post, error) {
	post := model.Post{
		ID:    &id,
		Title: title,
		Slug:  generateSlug(title),
		Body:  body,
	}
	if len(categories) > 0 {
		cats := make([]model.Category, 0, len(categories))
		for _, catID := range categories {
			cats = append(cats, model.Category{ID: catID})
		}
		post.Categories = &cats
	}
	up, err := f.storage.UpdatePost(ctx, post)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to update post: %w", err)
	}
	return up, nil
}

func (f *Forum) ListPosts(ctx context.Context, filter *model.PostFilter) ([]model.Post, error) {
	const op = "forum.ListPosts"
	log := f.log.With(slog.String("op", op))

	posts, err := f.storage.ListPosts(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get all posts: %w", err)
	}

	log.Debug("list of posts retrieved successfully", slog.Int("num", len(posts)))

	return posts, nil
}

func (f *Forum) ListCategories(ctx context.Context) ([]model.Category, error) {
	const op = "forum.ListCategories"
	log := f.log.With(slog.String("op", op))

	categories, err := f.storage.ListCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all categories: %w", err)
	}

	log.Debug("list of categories retrieved successfully", slog.Int("num", len(categories)))

	return categories, nil
}

func (f *Forum) AddComment(ctx context.Context, postId int64, authorId int64, parentCommentId *int64, body string) (model.Comment, error) {
	const op = "forum.AddComment"
	log := f.log.With(slog.String("op", op))

	// Validate parent comment (if any)
	if parentCommentId != nil {
		parent, err := f.storage.GetCommentByID(ctx, *parentCommentId)
		if err != nil {
			log.Debug("parent comment not found", slog.Any("error", err))
			return model.Comment{}, ErrCommentParent
		}
		if parent.PostID == nil || *parent.PostID != postId {
			log.Debug("parent comment not on same post")
			return model.Comment{}, ErrCommentParent
		}
		// Check depth: if parent is a reply (has parent), this is depth-3
		if parent.ParentCommentID != nil {
			log.Debug("attempt to reply to depth-2 comment")
			return model.Comment{}, ErrCommentDepth
		}
	}

	comment, err := f.storage.AddComment(postId, authorId, parentCommentId, body)
	if err != nil {
		return model.Comment{}, fmt.Errorf("failed to add comment: %w", err)
	}
	log.Debug("comment added successfully", "comment", comment)

	return comment, nil
}

func (f *Forum) RemoveComment(ctx context.Context, commentId int64, userId int64) error {
	const op = "forum.RemoveComment"
	log := f.log.With(slog.String("op", op))

	log.Debug("removing comment", "commentId", commentId)

	comment, err := f.storage.GetCommentByID(ctx, commentId)
	if err != nil {
		return fmt.Errorf("failed to get comment: %w", err)
	}
	if comment.AuthorID == nil || *comment.AuthorID != userId {
		return ErrNotCommentAuthor
	}

	err = f.storage.RemoveComment(ctx, commentId)
	if err != nil {
		return fmt.Errorf("failed to remove comment: %w", err)
	}

	log.Debug("comment removed successfully", "commentId", commentId)

	return nil
}

func normalizeReactionType(reactionType string) string {
	return strings.ToLower(strings.TrimSpace(reactionType))
}

func isSupportedReactionType(reactionType string) bool {
	switch reactionType {
	case "like", "dislike":
		return true
	default:
		return false
	}
}

func (f *Forum) TogglePostReaction(ctx context.Context, userID, postID int64, reactionType string) error {
	reactionType = normalizeReactionType(reactionType)
	if !isSupportedReactionType(reactionType) {
		return ErrInvalidReaction
	}

	_, err := f.storage.RetrievePost(ctx, &postID, nil, nil)
	if err != nil {
		return ErrPostNotFound
	}

	if err := f.storage.TogglePostReaction(ctx, userID, postID, reactionType); err != nil {
		return fmt.Errorf("failed to toggle post reaction: %w", err)
	}

	return nil
}

func (f *Forum) ToggleCommentReaction(ctx context.Context, userID, commentID int64, reactionType string) (string, error) {
	reactionType = normalizeReactionType(reactionType)
	if !isSupportedReactionType(reactionType) {
		return "", ErrInvalidReaction
	}

	comment, err := f.storage.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrCommentNotFound
		}
		return "", fmt.Errorf("failed to get comment target: %w", err)
	}

	if comment.PostID == nil {
		return "", ErrCommentNotFound
	}

	if err := f.storage.ToggleCommentReaction(ctx, userID, *comment.PostID, commentID, reactionType); err != nil {
		return "", fmt.Errorf("failed to toggle comment reaction: %w", err)
	}

	post, err := f.storage.RetrievePost(ctx, comment.PostID, nil, nil)
	if err != nil {
		return "", nil
	}

	return post.Slug, nil
}
