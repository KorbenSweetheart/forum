package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
	"html/template"
	"strings"
)

// CreateUser adds a single user record to database.
func (s *Storage) CreateUser(ctx context.Context, u *model.User) error {
	query := `
        INSERT INTO users (email, username, password_hash)
        VALUES (?, ?, ?);
    `

	result, err := s.db.ExecContext(ctx, query, u.Email, u.Username, u.PasswordHash)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	// Retrieve the auto-incremented ID
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	// Update the pointer so the caller has the new ID
	u.ID = id

	return nil
}

func (s *Storage) ValidateUsernameAndEmail(ctx context.Context, username, email string) error {

	query := `SELECT username, email FROM users WHERE username = ? COLLATE NOCASE OR email = ? COLLATE NOCASE`

	var existingUsername, existingEmail string
	err := s.db.QueryRowContext(ctx, query, username, email).Scan(&existingUsername, &existingEmail)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to query rows during validation: %w", err)
	}

	if err == nil {
		var errs []error
		if strings.EqualFold(existingUsername, username) {
			errs = append(errs, model.ErrUsernameIsTaken)
		}
		if strings.EqualFold(existingEmail, email) {
			errs = append(errs, model.ErrEmailIsTaken)
		}
		return errors.Join(errs...)
	}

	return nil
}

// User fetches a single user record by it's ID.
func (s *Storage) User(ctx context.Context, userID int64) (model.User, error) {
	query := `SELECT id, email, username, about, profile_emoji, password_hash, created_at FROM users WHERE id = ?`

	var u model.User

	var aboutContent string // Temporary variable to scan the string content
	err := s.db.QueryRowContext(ctx, query, userID).Scan(&u.ID, &u.Email, &u.Username, &aboutContent, &u.ProfileEmoji, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, fmt.Errorf("user not found")
		}
		return u, fmt.Errorf("failed to fetch user: id %d, error %w", userID, err)
	}
	u.About = template.HTML(aboutContent) // Convert to template.HTML

	return u, nil
}

func (s *Storage) UpdateUserAbout(ctx context.Context, userID int64, about string) error {
	query := `UPDATE users SET about = ? WHERE id = ?`

	_, err := s.db.ExecContext(ctx, query, about, userID)
	if err != nil {
		return fmt.Errorf("failed to update user about: %w", err)
	}
	return nil
}

func (s *Storage) UpdateUserProfileEmoji(ctx context.Context, userID int64, emoji string) error {
	query := `UPDATE users SET profile_emoji = ? WHERE id = ?`

	_, err := s.db.ExecContext(ctx, query, emoji, userID)
	if err != nil {
		return fmt.Errorf("failed to update user profile emoji: %w", err)
	}
	return nil
}

// UserByEmail fetches a single user record by email.
func (s *Storage) UserByEmail(ctx context.Context, email string) (model.User, error) {
	query := `SELECT id, email, username, password_hash, created_at FROM users WHERE email = ?`

	var u model.User

	err := s.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, model.ErrUserNotFound
		}
		return u, fmt.Errorf("failed to fetch user by email: %w", err)
	}

	return u, nil
}

// UserByUsername fetches a single user record by username.
func (s *Storage) UserByUsername(ctx context.Context, username string) (model.User, error) {
	query := `SELECT id, email, username, about, profile_emoji, password_hash, created_at FROM users WHERE username = ? COLLATE NOCASE`

	var u model.User

	var aboutContent string // Temporary variable to scan the string content
	err := s.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Email, &u.Username, &aboutContent, &u.ProfileEmoji, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, fmt.Errorf("user not found")
		}
		return u, fmt.Errorf("failed to fetch user: %w", err)
	}
	u.About = template.HTML(aboutContent) // Convert to template.HTML

	return u, nil
}

// UserReaction returns a specific user's reaction to an item (1, -1, or 0 if none).
func (s *Storage) UserReaction(ctx context.Context, userID int64, targetType string, targetID int64) (int, error) {
	var query string
	var args []any

	switch strings.ToLower(strings.TrimSpace(targetType)) {
	case "post":
		query = `SELECT "type" FROM reactions WHERE user_id = ? AND post_id = ? AND comment_id IS NULL AND "type" IN ('like', 'dislike') LIMIT 1`
		args = []any{userID, targetID}
	case "comment":
		query = `SELECT "type" FROM reactions WHERE user_id = ? AND comment_id = ? AND "type" IN ('like', 'dislike') LIMIT 1`
		args = []any{userID, targetID}
	default:
		return 0, fmt.Errorf("unsupported reaction target type: %s", targetType)
	}

	var reactionType string
	err := s.db.QueryRowContext(ctx, query, args...).Scan(&reactionType)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to fetch user reaction: %w", err)
	}

	switch reactionType {
	case "like":
		return 1, nil
	case "dislike":
		return -1, nil
	default:
		return 0, nil
	}
}
