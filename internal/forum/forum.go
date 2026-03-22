package forum

import (
	"context"
	"errors"
	"fmt"
	"forum/internal/model"
	"forum/internal/storage"
	"log/slog"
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

type DataProvider interface {
	CreateUser(ctx context.Context, u *model.User) error
	CreateSession(ctx context.Context, sess model.Session) error
	DeleteSession(ctx context.Context, uuid string) error
	UserByEmailAndPasswordHash(ctx context.Context, email, passwordHash string) (model.User, error)
	SessionByID(ctx context.Context, sessID string) (model.Session, error)
	GetPostBySlug(ctx context.Context, slug string) *model.Post
}

type Forum struct {
	storage DataProvider
}

func New(s DataProvider) *Forum {
	return &Forum{
		storage: s,
	}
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

	hash, err := bcrypt.GenerateFromPassword([]byte(pw), 9) // Rounds (Cost Factor): 9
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

	email = strings.TrimSpace(email)

	passHash, err := bcrypt.GenerateFromPassword([]byte(pw), 9) // Rounds (Cost Factor): 9
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to generate hash from password: %w", err)
	}

	user, err := f.storage.UserByEmailAndPasswordHash(ctx, email, string(passHash))
	if err != nil {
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

func (f *Forum) GetPostBySlug(ctx context.Context, slug string) (model.Post, error) {
	post := f.storage.GetPostBySlug(ctx, slug)
	if post == nil {
		return model.Post{}, fmt.Errorf("post not found")
	}
	return *post, nil
}
