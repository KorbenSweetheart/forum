package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/model"
)

func (s *Storage) GetPostBySlug(ctx context.Context, slug string) (model.Post, error) {
	post_query := `SELECT
		p."id",
		p."title",
		p."slug",
		p."body",
		p."created_at",
		u."id" as user__id,
		u."email" as user__email,
		u."username" as user__username,
		u."created_at" as user__created_at,
		SUM(CASE WHEN r.type = 'like' THEN 1 ELSE 0 END) as likes,
		SUM(CASE WHEN r.type = 'dislike' THEN 1 ELSE 0 END) as dislikes,
		SUM(CASE WHEN r.type = 'view' THEN 1 ELSE 0 END) as views
	FROM posts p
	LEFT JOIN users u
		ON p.user_id = u.id
	LEFT JOIN reactions r
	ON r.post_id = p.id AND r.comment_id IS NULL
	WHERE p.slug = ?
	GROUP BY p.id
	ORDER BY p.created_at DESC
	LIMIT 1
	`

	var p model.Post
	var pu model.User
	var pr model.ReactionSummary

	err := s.db.QueryRowContext(ctx, post_query, slug).Scan(&p.ID, &p.Title, &p.Slug, &p.Body, &p.CreatedAt, &pu.ID, &pu.Email, &pu.Username, &pu.CreatedAt, &pr.Likes, &pr.Dislikes, &pr.Views)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Post{}, fmt.Errorf("post not found: %w", err)
		}
		s.log.Error("failed to fetch post by slug", "slug", slug, "error", err)
		return model.Post{}, fmt.Errorf("failed to fetch post by slug: %w", err)
	}
	p.User = &pu
	p.ReactionSummary = &pr

	comments_query := `SELECT
		c."id",
		c."post_id",
		c."user_id",
		c."parent_comment_id",
		c."body",
		c."created_at",
		u."id" as user__id,
		u."email" as user__email,
		u."username" as user__username,
		u."created_at" as user__created_at,
		SUM(CASE WHEN r.type = 'like' THEN 1 ELSE 0 END) as likes,
		SUM(CASE WHEN r.type = 'dislike' THEN 1 ELSE 0 END) as dislikes,
		SUM(CASE WHEN r.type = 'view' THEN 1 ELSE 0 END) as views
	FROM comments c
	LEFT JOIN users u
		ON c.user_id = u.id
	LEFT JOIN reactions r
		ON r.post_id = c.post_id AND r.comment_id = c.id
	WHERE c.post_id = ?
	GROUP BY c.id
	ORDER BY c.created_at ASC
	`

	rows, err := s.db.QueryContext(ctx, comments_query, p.ID)
	if err != nil {
		s.log.Error("failed to fetch comments for post", "post_id", p.ID, "error", err)
		return model.Post{}, fmt.Errorf("failed to fetch comments for post: %w", err)
	}
	defer rows.Close()

	var comments []model.Comment

	for rows.Next() {
		var c model.Comment
		var r model.ReactionSummary
		var cu model.User
		s.log.Debug("scanning comment row", "post_id", p.ID)
		if err := rows.Scan(&c.ID, &c.PostId, &c.UserID, &c.ParentCommentId, &c.Body, &c.CreatedAt, &cu.ID, &cu.Email, &cu.Username, &cu.CreatedAt, &r.Likes, &r.Dislikes, &r.Views); err != nil {
			s.log.Error("failed to scan comment row", "post_id", p.ID, "error", err)
			continue
		}
		c.User = &cu
		c.ReactionSummary = &r
		comments = append(comments, c)
	}

	p.Comments = &comments

	return p, nil
}

func (s *Storage) CreatePost(ctx context.Context, post model.Post) (model.Post, error) {
	query := `INSERT INTO posts (user_id, title, slug, body) VALUES (?, ?, ?, ?)`
	result, err := s.db.ExecContext(ctx, query, post.UserID, post.Title, post.Slug, post.Body)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to insert post: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to get last insert id: %w", err)
	}
	post.ID = &id
	return post, nil
}
