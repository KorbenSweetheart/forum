package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
	"strings"
)

// CreateUser adds a single user record to database.
func (s *Storage) CreateUser(ctx context.Context, u *model.User) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin create user transaction: %w", err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	query := `
        INSERT INTO users (email, username, password_hash)
        VALUES (?, ?, ?);
    `

	result, err := tx.ExecContext(ctx, query, u.Email, u.Username, u.PasswordHash)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	// Retrieve the auto-incremented ID
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO user_profiles (user_id)
		VALUES (?)
	`, id); err != nil {
		return fmt.Errorf("failed to create default user profile: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit create user transaction: %w", err)
	}

	// Update the pointer so the caller has the new ID
	u.ID = id

	return nil
}

func (s *Storage) ValidateUsernameAndEmail(ctx context.Context, username, email string) error {

	query := `SELECT username, email FROM users WHERE username = ? OR email = ?`

	var existingUsername, existingEmail string
	err := s.db.QueryRowContext(ctx, query, username, email).Scan(&existingUsername, &existingEmail)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to query rows during validation")
	}

	if err == nil {
		var errs []error
		if existingUsername == username {
			errs = append(errs, model.ErrUsernameIsTaken)
		}
		if existingEmail == email {
			errs = append(errs, model.ErrEmailIsTaken)
		}
		return errors.Join(errs...)
	}

	return nil
}

// User fetches a single user record by it's ID.
func (s *Storage) User(ctx context.Context, userID int64) (model.User, error) {
	query := `SELECT id, email, username, password_hash, created_at FROM users WHERE id = ?`

	var u model.User

	err := s.db.QueryRowContext(ctx, query, userID).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, fmt.Errorf("user not found")
		}
		return u, fmt.Errorf("failed to fetch user: id %d, error %w", userID, err)
	}

	return u, nil
}

func (s *Storage) UserAbout(ctx context.Context, userID int64) (string, error) {
	var about string
	err := s.db.QueryRowContext(ctx, `SELECT about FROM user_profiles WHERE user_id = ?`, userID).Scan(&about)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to fetch user about: %w", err)
	}
	return about, nil
}

func (s *Storage) UserProfileEmoji(ctx context.Context, userID int64) (string, error) {
	var emoji string
	err := s.db.QueryRowContext(ctx, `SELECT profile_emoji FROM user_profiles WHERE user_id = ?`, userID).Scan(&emoji)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "👑", nil
		}
		return "", fmt.Errorf("failed to fetch user profile emoji: %w", err)
	}
	if emoji == "" {
		return "👑", nil
	}
	return emoji, nil
}

func (s *Storage) UpdateUserAbout(ctx context.Context, userID int64, about string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_profiles (user_id, about)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET about = excluded.about
	`, userID, about)
	if err != nil {
		return fmt.Errorf("failed to update user about: %w", err)
	}
	return nil
}

func (s *Storage) UpdateUserProfileEmoji(ctx context.Context, userID int64, emoji string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_profiles (user_id, profile_emoji)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET profile_emoji = excluded.profile_emoji
	`, userID, emoji)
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
	query := `SELECT id, email, username, password_hash, created_at FROM users WHERE username = ?`

	var u model.User

	err := s.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, fmt.Errorf("user not found")
		}
		return u, fmt.Errorf("failed to fetch user: %w", err)
	}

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
