package sqlite

import (
	"context"
	"database/sql"
	"forum/internal/model"
	"log/slog"
)

// GetCommentByID fetches a comment by its ID.
func (s *Storage) GetCommentByID(ctx context.Context, commentId int64) (model.Comment, error) {
	const op = "sqlite.Storage.GetCommentByID"

	s.log.Debug("fetching comment by id", slog.String("op", op), slog.Int64("commentId", commentId))

	row := s.db.QueryRowContext(ctx, `SELECT id, post_id, author_id, parent_comment_id, body, created_at FROM comments WHERE id = ?`, commentId)
	var c model.Comment
	err := row.Scan(&c.ID, &c.PostID, &c.AuthorID, &c.ParentCommentID, &c.Body, &c.CreatedAt)
	if err != nil {
		return model.Comment{}, err
	}

	return c, nil
}

func (s *Storage) AddComment(postId int64, authorId int64, parentCommentId *int64, body string) (model.Comment, error) {
	const op = "sqlite.Storage.AddComment"

	s.log.Debug("adding comment", slog.String("op", op), slog.Int64("postId", postId), slog.Any("parentCommentId", parentCommentId))

	insertCtx := InsertContext{
		Table:     `"comments"`,
		Fields:    `"post_id", "author_id", "parent_comment_id", "body"`,
		Values:    `(?, ?, ?, ?)`,
		Returning: `"id", "post_id", "author_id", "parent_comment_id", "body", "created_at"`,
	}

	query, err := insertCtx.Render()
	if err != nil {
		return model.Comment{}, err
	}

	comment := model.Comment{}
	err = s.db.QueryRow(query, postId, authorId, parentCommentId, body).Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.ParentCommentID, &comment.Body, &comment.CreatedAt)
	if err != nil {
		return model.Comment{}, err
	}

	s.log.Debug("comment added", slog.String("op", op), slog.Int64("commentId", *comment.ID))

	return comment, nil
}

func (s *Storage) RemoveComment(ctx context.Context, commentId int64) error {
	const op = "sqlite.Storage.RemoveComment"

	s.log.Debug("removing comment", slog.String("op", op), slog.Int64("commentId", commentId))

	deleteCtx := DeleteContext{
		Table: `"comments"`,
		Where: `"id" = ?`,
	}

	query, err := deleteCtx.Render()
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, query, commentId)
	if err != nil {
		return err
	}

	s.log.Debug("comment removed", slog.String("op", op), slog.Int64("commentId", commentId))

	return nil
}

func (s *Storage) CountCommentsByUser(ctx context.Context, userID int64) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM comments WHERE author_id = ?`, userID).Scan(&count)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	return count, nil
}
