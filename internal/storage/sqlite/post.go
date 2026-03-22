package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"forum/internal/model"
)

func (s *Storage) GetPostBySlug(ctx context.Context, slug string) *model.Post {
	query := `SELECT id, title, slug, body, created_at FROM posts WHERE slug = ?`

	var p model.Post

	err := s.db.QueryRowContext(ctx, query, slug).Scan(&p.ID, &p.Title, &p.Slug, &p.Body, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		s.log.Error("failed to fetch post by slug", "slug", slug, "error", err)
		return nil
	}

	return &p
}
