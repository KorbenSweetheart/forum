package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (s *Storage) PostReactionByUser(ctx context.Context, userID, postID int64) (string, error) {
	query := `
		SELECT "type"
		FROM reactions
		WHERE user_id = ? AND post_id = ? AND comment_id IS NULL AND "type" IN ('like', 'dislike')
		LIMIT 1
	`

	var reactionType string
	err := s.db.QueryRowContext(ctx, query, userID, postID).Scan(&reactionType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to fetch user post reaction: %w", err)
	}

	return reactionType, nil
}

func (s *Storage) CommentReactionByUser(ctx context.Context, userID, commentID int64) (string, error) {
	query := `
		SELECT "type"
		FROM reactions
		WHERE user_id = ? AND comment_id = ? AND "type" IN ('like', 'dislike')
		LIMIT 1
	`

	var reactionType string
	err := s.db.QueryRowContext(ctx, query, userID, commentID).Scan(&reactionType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("failed to fetch user comment reaction: %w", err)
	}

	return reactionType, nil
}

func (s *Storage) TogglePostReaction(ctx context.Context, userID, postID int64, reactionType string) error {
	currentReaction, err := s.PostReactionByUser(ctx, userID, postID)
	if err != nil {
		return err
	}

	return s.withTx(ctx, func(tx *sql.Tx) error {
		if currentReaction == reactionType {
			_, err := tx.ExecContext(ctx, `
				DELETE FROM reactions
				WHERE user_id = ? AND post_id = ? AND comment_id IS NULL AND "type" = ?
			`, userID, postID, reactionType)
			if err != nil {
				return fmt.Errorf("failed to remove existing post reaction: %w", err)
			}
			return nil
		}

		if currentReaction == "" {
			_, err := tx.ExecContext(ctx, `
				INSERT INTO reactions (user_id, post_id, comment_id, "type")
				VALUES (?, ?, NULL, ?)
			`, userID, postID, reactionType)
			if err != nil {
				return fmt.Errorf("failed to insert post reaction: %w", err)
			}
			return nil
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE reactions
			SET "type" = ?
			WHERE user_id = ? AND post_id = ? AND comment_id IS NULL AND "type" IN ('like', 'dislike')
		`, reactionType, userID, postID)
		if err != nil {
			return fmt.Errorf("failed to replace post reaction: %w", err)
		}

		return nil
	})
}

func (s *Storage) ToggleCommentReaction(ctx context.Context, userID, postID, commentID int64, reactionType string) error {
	currentReaction, err := s.CommentReactionByUser(ctx, userID, commentID)
	if err != nil {
		return err
	}

	return s.withTx(ctx, func(tx *sql.Tx) error {
		if currentReaction == reactionType {
			_, err := tx.ExecContext(ctx, `
				DELETE FROM reactions
				WHERE user_id = ? AND comment_id = ? AND "type" = ?
			`, userID, commentID, reactionType)
			if err != nil {
				return fmt.Errorf("failed to remove existing comment reaction: %w", err)
			}
			return nil
		}

		if currentReaction == "" {
			_, err := tx.ExecContext(ctx, `
				INSERT INTO reactions (user_id, post_id, comment_id, "type")
				VALUES (?, ?, ?, ?)
			`, userID, postID, commentID, reactionType)
			if err != nil {
				return fmt.Errorf("failed to insert comment reaction: %w", err)
			}
			return nil
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE reactions
			SET "type" = ?
			WHERE user_id = ? AND comment_id = ? AND "type" IN ('like', 'dislike')
		`, reactionType, userID, commentID)
		if err != nil {
			return fmt.Errorf("failed to replace comment reaction: %w", err)
		}

		return nil
	})
}
