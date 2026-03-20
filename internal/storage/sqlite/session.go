package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/domain"
	"forum/internal/storage"
)

// CreateSession adds a single session record to database.
func (s *Storage) CreateSession(ctx context.Context, sess domain.Session) error {
	query := `INSERT INTO sessions (id, user_id) VALUES (?, ?)`

	_, err := s.db.ExecContext(ctx, query, sess.ID, sess.UserID)
	if err != nil {
		return fmt.Errorf("failed to insert session: %w", err)
	}

	return nil
}

func (s *Storage) DeleteSession(ctx context.Context, uuid string) error {
	query := `DELETE FROM sessions WHERE id = ?`

	res, err := s.db.ExecContext(ctx, query, uuid)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return storage.ErrSessionNotFound
	}

	return nil
}

// SessionByID fetches a session record by sessionID.
func (s *Storage) SessionByID(ctx context.Context, sessID string) (domain.Session, error) {
	query := `
		SELECT s.id, s.user_id, s.expires_at, s.created_at, u.username
		FROM sessions s
		JOIN users u ON s.user_id = u.id
		WHERE s.id = ?
	`

	var sess domain.Session

	err := s.db.QueryRowContext(ctx, query, sessID).Scan(&sess.ID, &sess.UserID, &sess.ExpiresAt, &sess.CreatedAt, &sess.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Session{}, storage.ErrSessionNotFound
		}
		return domain.Session{}, fmt.Errorf("failed to fetch user session: %w", err)
	}

	return sess, nil
}
