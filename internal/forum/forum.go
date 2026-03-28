package forum

import (
	"context"
	"errors"
	"fmt"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/storage"
	"forum/internal/storage/sqlite"
	"log/slog"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCreds      = errors.New("invalid credentials")
	ErrInvalidEmail      = errors.New("invalid email address")
	ErrInvalidName       = errors.New("invalid username")
	ErrInvalidPass       = errors.New("invalid password")
	ErrUserAlreadyExists = errors.New("user already exists")
	// Username already taken
)

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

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

func (f *Forum) GeneratePasswordHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 9) // Rounds (Cost Factor): 9
	if err != nil {
		return "", fmt.Errorf("failed to generate hash from password: %w", err)
	}
	return string(hash), nil
}

// Register creates a user profile, adds a record to the db table, prepopulates the ID, and returns it to the caller.
func (f *Forum) Register(ctx context.Context, email, name, pw string) (model.User, error) {
	const op = "forum.Register"

	// TODO: Move into separate methods that will be called from the handler.
	email = strings.ToLower(strings.TrimSpace(email))
	_, err := mail.ParseAddress(email)
	if err != nil {
		return model.User{}, ErrInvalidEmail
	}

	if !validateUsernameRegex(name) {
		return model.User{}, ErrInvalidName
	}

	if len(pw) < 8 {
		return model.User{}, ErrInvalidPass
	}
	// till here

	hash, err := f.GeneratePasswordHash(pw)
	if err != nil {
		return model.User{}, fmt.Errorf("failed to generate hash from password: %w", err)
	}

	u := &model.User{
		Email:        email,
		Username:     name,
		PasswordHash: string(hash),
	}
	// email, username, password_hash
	// log.Info("registering user")

	// Note: User ID prepopulated from the db with LastInsertId() func.
	if err := f.storage.CreateUser(ctx, u); err != nil {
		return model.User{}, fmt.Errorf("failed to create user: %w", err)
	}

	// log.Info("user registered successfully")

	return *u, nil
}

// Login creates a session if credentials are valid and returns a session data, username back to the caller.
func (f *Forum) Login(ctx context.Context, email, pw string) (model.Session, error) {
	// const op = "forum.Login"

	// log := f.log.With(
	// 	slog.String("op", op),
	// )

	slog.Info("starting login")

	email = strings.ToLower(strings.TrimSpace(email))

	user, err := f.storage.UserByEmail(ctx, email)
	if err != nil {
		f.log.Debug("login failed", "email", email, "error", err)
		return model.Session{}, ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(pw)); err != nil {
		f.log.Debug("login failed", "email", email, "error", err)
		return model.Session{}, ErrInvalidCreds
	}

	slog.Info("creating session UUID")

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

	slog.Info("session created successfully")

	slog.Info("login completed successfully")

	return *sess, nil
}

// Logout .
func (f *Forum) Logout(ctx context.Context, UUID string) error {
	const op = "forum.Logout"

	log := slog.With(
		slog.String("op", op),
	)

	log.Info("starting logout")

	// using UUID delete the session record from the table
	err := f.storage.DeleteSession(ctx, UUID)
	if err != nil {
		if errors.Is(err, storage.ErrSessionNotFound) {
			return fmt.Errorf("failed to delete session: %w", err)
		}
		return fmt.Errorf("unexpected error: %w", err)
	}

	log.Info("logout completed successfully")

	return nil
}

// ValidateSession checks the session UUID and returns the UserID if the session is valid.
func (f *Forum) ValidateSession(ctx context.Context, sessID string) (int64, string, error) {
	// get session by UUID string
	sess, err := f.storage.SessionByID(ctx, sessID)
	if err != nil {
		if errors.Is(err, storage.ErrSessionNotFound) {
			return 0, "", storage.ErrInvalidSession
		}
		return 0, "", fmt.Errorf("failed to get session record: %w", err)
	}

	if time.Now().UTC().After(sess.ExpiresAt) {
		err := f.storage.DeleteSession(ctx, sessID)
		if err != nil && !errors.Is(err, storage.ErrSessionNotFound) {
			return 0, "", fmt.Errorf("failed to delete expired session: %w", err)
		}
		return 0, "", storage.ErrInvalidSession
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

	if query := q.Get("q"); q.Has("q") && len(query) > 0 {
		filter.Query = &query
	}

	if category := q.Get("category"); q.Has("category") && len(category) > 0 {
		filter.Category = &category
	}

	if user, ok := middleware.GetUser(r.Context()); ok {
		if listType := q.Get("posts"); q.Has("posts") && len(listType) > 0 {
			listType := q.Get("posts")
			switch listType {
			case "my-posts":
				filter.UserID = &user.UserID
			case "liked":
				filter.OnlyLikedByUserID = &user.UserID
			default:
				// invalid list type, ignore the parameter
				return filter
			}
		}
	}

	return filter
}

func (f *Forum) CreatePost(ctx context.Context, title string, body string, userId int64) (model.Post, error) {
	post := model.Post{
		Title:  title,
		Body:   body,
		UserID: &userId,
		Slug:   generateSlug(title),
	}
	sp, err := f.storage.CreatePost(ctx, post)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to create post: %w", err)
	}
	return sp, nil
}

func (f *Forum) RetrievePost(ctx context.Context, id *int64, slug *string, includeRelated *bool) (model.Post, error) {
	post, err := f.storage.Retrieve(ctx, id, slug, includeRelated)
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

func (f *Forum) UpdatePost(ctx context.Context, id int64, title string, body string) (model.Post, error) {
	post := model.Post{
		ID:    &id,
		Title: title,
		Body:  body,
	}
	up, err := f.storage.UpdatePost(ctx, post)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to update post: %w", err)
	}
	return up, nil
}

func (f *Forum) ListPosts(ctx context.Context, filter *model.PostFilter) ([]model.Post, error) {
	posts, err := f.storage.ListPosts(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get all posts: %w", err)
	}
	return posts, nil
}
