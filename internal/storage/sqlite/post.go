package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/model"
	"log/slog"
	"strings"
)

const postRankingOrderBy = `(
	COALESCE((
		SELECT SUM(
			CASE
				WHEN "r2"."type" = 'like' THEN 1
				WHEN "r2"."type" = 'dislike' THEN -1
				ELSE 0
			END
		)
		FROM "reactions" "r2"
		WHERE "r2"."post_id" = "p"."id" AND "r2"."comment_id" IS NULL
	), 0)
	+ 2 * COALESCE((
		SELECT COUNT(*)
		FROM "comments" "c2"
		WHERE "c2"."post_id" = "p"."id"
	), 0)
) DESC, "p"."created_at" DESC`

func sqlInPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}

	placeholders := make([]string, n)
	for i := range placeholders {
		placeholders[i] = "?"
	}
	return strings.Join(placeholders, ", ")
}

func (s *Storage) buildListCommentsByPostIDsQuery(filter *model.PostFilter, postIDs []int64) (SelectContext, []any) {
	Fields := aliasColumns("c", model.CommentsColumns, nil)
	Joins := []string{}
	GroupBy := []string{}
	args := make([]any, 0, len(postIDs))

	if filter.ShouldIncludeAuthor() {
		relation := "author"
		Fields = append(Fields, aliasColumns("u", model.UsersColumns, &relation)...)
		Joins = append(Joins, `LEFT JOIN "users" "u" ON "c"."author_id" = "u"."id"`)
		Fields = append(Fields, `"u"."profile_emoji" as "author__profile_emoji"`)
	}

	if filter.ShouldIncludeReactionSummary() {
		Fields = append(Fields, `SUM(CASE WHEN "r"."type" = 'like' THEN 1 ELSE 0 END) as "reaction_summary__likes"`)
		Fields = append(Fields, `SUM(CASE WHEN "r"."type" = 'dislike' THEN 1 ELSE 0 END) as "reaction_summary__dislikes"`)
		Fields = append(Fields, `SUM(CASE WHEN "r"."type" = 'view' THEN 1 ELSE 0 END) as "reaction_summary__views"`)
		Joins = append(Joins, `LEFT JOIN "reactions" "r" ON "r"."post_id" = "c"."post_id" AND "r"."comment_id" = "c"."id"`)
		GroupBy = append(GroupBy, `"c"."id"`)
	}

	for _, id := range postIDs {
		args = append(args, id)
	}

	where := fmt.Sprintf(`"c"."post_id" IN (%s)`, sqlInPlaceholders(len(postIDs)))

	return SelectContext{
		Fields:  strings.Join(Fields, ", "),
		Table:   `"comments" "c"`,
		Joins:   strings.Join(Joins, " "),
		Where:   where,
		GroupBy: strings.Join(GroupBy, ", "),
		OrderBy: `"c"."created_at" ASC`,
		Limit:   "",
	}, args
}

func (s *Storage) listCommentsByPostIDs(ctx context.Context, filter *model.PostFilter, postIDs []int64) (map[int64][]model.Comment, error) {
	if len(postIDs) == 0 {
		return map[int64][]model.Comment{}, nil
	}

	commentsQuery, args := s.buildListCommentsByPostIDsQuery(filter, postIDs)
	sql, err := commentsQuery.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render SQL query: %w", err)
	}

	s.log.Debug("executing ListCommentsByPostIDs query", "query", sql, "args", args)

	rows, err := s.db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	commentsByPostID := make(map[int64][]model.Comment)
	for rows.Next() {
		var c model.Comment
		scanTargets := []any{&c.ID, &c.PostID, &c.AuthorID, &c.ParentCommentID, &c.Body, &c.CreatedAt}

		if filter.ShouldIncludeAuthor() {
			author := &model.User{}
			c.Author = author
			scanTargets = append(scanTargets, &author.ID, &author.Email, &author.Username, &author.CreatedAt, &author.ProfileEmoji)
		}

		if filter.ShouldIncludeReactionSummary() {
			reactionSummary := &model.ReactionSummary{}
			c.ReactionSummary = reactionSummary
			scanTargets = append(scanTargets, &reactionSummary.Likes, &reactionSummary.Dislikes, &reactionSummary.Views)
		}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, fmt.Errorf("failed to scan comment row: %w", err)
		}

		if c.PostID == nil {
			continue
		}

		commentsByPostID[*c.PostID] = append(commentsByPostID[*c.PostID], c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over comment rows: %w", err)
	}

	return commentsByPostID, nil
}

func (s *Storage) buildListCategoriesByPostIDsQuery(postIDs []int64) (SelectContext, []any) {
	fields := []string{`"pc"."post_id"`}
	fields = append(fields, aliasColumns("c", model.CategoriesColumns, nil)...)
	args := make([]any, 0, len(postIDs))

	for _, id := range postIDs {
		args = append(args, id)
	}

	where := fmt.Sprintf(`"pc"."post_id" IN (%s)`, sqlInPlaceholders(len(postIDs)))

	return SelectContext{
		Fields:  strings.Join(fields, ", "),
		Table:   `"post_categories" "pc"`,
		Joins:   `JOIN "categories" "c" ON "pc"."category_id" = "c"."id"`,
		Where:   where,
		GroupBy: "",
		OrderBy: `"pc"."post_id" ASC, "c"."name" ASC`,
		Limit:   "",
	}, args
}

func (s *Storage) listCategoriesByPostIDs(ctx context.Context, postIDs []int64) (map[int64][]model.Category, error) {
	if len(postIDs) == 0 {
		return map[int64][]model.Category{}, nil
	}

	categoriesQuery, args := s.buildListCategoriesByPostIDsQuery(postIDs)
	sql, err := categoriesQuery.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render SQL query: %w", err)
	}

	s.log.Debug("executing ListCategoriesByPostIDs query", "query", sql, "args", args)

	rows, err := s.db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer rows.Close()

	categoriesByPostID := make(map[int64][]model.Category)
	for rows.Next() {
		var postID int64
		var category model.Category

		if err := rows.Scan(&postID, &category.ID, &category.Name, &category.Slug); err != nil {
			return nil, fmt.Errorf("failed to scan category row: %w", err)
		}

		categoriesByPostID[postID] = append(categoriesByPostID[postID], category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over category rows: %w", err)
	}

	return categoriesByPostID, nil
}

func (s *Storage) buildListReactionsByPostIDsQuery(postIDs []int64) (SelectContext, []any) {
	fields := aliasColumns("r", model.ReactionsColumns, nil)
	args := make([]any, 0, len(postIDs))

	for _, id := range postIDs {
		args = append(args, id)
	}

	where := fmt.Sprintf(`"r"."post_id" IN (%s) AND "r"."comment_id" IS NULL`, sqlInPlaceholders(len(postIDs)))

	return SelectContext{
		Fields:  strings.Join(fields, ", "),
		Table:   `"reactions" "r"`,
		Joins:   "",
		Where:   where,
		GroupBy: "",
		OrderBy: `"r"."created_at" ASC`,
		Limit:   "",
	}, args
}

func (s *Storage) listReactionsByPostIDs(ctx context.Context, postIDs []int64) (map[int64][]model.Reaction, error) {
	if len(postIDs) == 0 {
		return map[int64][]model.Reaction{}, nil
	}

	reactionsQuery, args := s.buildListReactionsByPostIDsQuery(postIDs)
	sql, err := reactionsQuery.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render SQL query: %w", err)
	}

	s.log.Debug("executing ListReactionsByPostIDs query", "query", sql, "args", args)

	rows, err := s.db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query reactions: %w", err)
	}
	defer rows.Close()

	reactionsByPostID := make(map[int64][]model.Reaction)
	for rows.Next() {
		var reaction model.Reaction

		if err := rows.Scan(&reaction.ID, &reaction.UserID, &reaction.PostID, &reaction.CommentID, &reaction.Type, &reaction.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan reaction row: %w", err)
		}

		if reaction.PostID == nil {
			continue
		}

		postID := int64(*reaction.PostID)
		reactionsByPostID[postID] = append(reactionsByPostID[postID], reaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over reaction rows: %w", err)
	}

	return reactionsByPostID, nil
}

func collectPostIDs(posts []model.Post) []int64 {
	postIDs := make([]int64, 0, len(posts))
	for _, post := range posts {
		if post.ID != nil {
			postIDs = append(postIDs, *post.ID)
		}
	}

	return postIDs
}

func appendPostAuthorSelection(fields, joins *[]string) {
	relation := "author"
	*fields = append(*fields, aliasColumns("u", model.UsersColumns, &relation)...)
	*joins = append(*joins, `JOIN "users" "u" ON "p"."author_id" = "u"."id"`)
	*fields = append(*fields, `"u"."profile_emoji" as "author__profile_emoji"`)
}

func appendPostReactionSummarySelection(fields, joins, groupBy *[]string, includeComments bool) {
	*fields = append(*fields, `SUM(CASE WHEN "r"."type" = 'like' THEN 1 ELSE 0 END) as "reaction_summary__likes"`)
	*fields = append(*fields, `SUM(CASE WHEN "r"."type" = 'dislike' THEN 1 ELSE 0 END) as "reaction_summary__dislikes"`)
	*fields = append(*fields, `SUM(CASE WHEN "r"."type" = 'view' THEN 1 ELSE 0 END) as "reaction_summary__views"`)
	*joins = append(*joins, `LEFT JOIN "reactions" "r" ON "r"."post_id" = "p"."id" AND "r"."comment_id" IS NULL`)

	if includeComments {
		// Comments are loaded in a separate query when includeRelated=true.
		*fields = append(*fields, `0 as "reaction_summary__comments_count"`)
	} else {
		*fields = append(*fields, `(SELECT COUNT(*) FROM "comments" WHERE "comments"."post_id" = "p"."id") as "reaction_summary__comments_count"`)
	}

	*groupBy = append(*groupBy, `"p"."id"`)
}

func appendPostCriteriaFilter(log *slog.Logger, filter *model.PostFilter, where *[]string, args *[]any) {
	if filter.ID != nil {
		*where = append(*where, `"p"."id" = ?`)
		*args = append(*args, *filter.ID)
	}

	if filter.Slug != nil {
		*where = append(*where, `"p"."slug" = ?`)
		*args = append(*args, *filter.Slug)
	}

	if filter.UserID != nil {
		*where = append(*where, `"p"."author_id" = ?`)
		*args = append(*args, *filter.UserID)
	}

	if filter.Category != nil {
		category := strings.TrimSpace(*filter.Category)
		if category != "" {
			log.Debug("Filtering posts by category", "category", category)
			*where = append(*where, `EXISTS (SELECT 1 FROM "post_categories" "pc" JOIN "categories" "c" ON "pc"."category_id" = "c"."id" WHERE "pc"."post_id" = "p"."id" AND "c"."slug" = ?)`)
			*args = append(*args, category)
		}
	}

	if filter.Query != nil {
		query := strings.TrimSpace(*filter.Query)
		if query != "" {
			*where = append(*where, `("p"."title" LIKE ? OR "p"."body" LIKE ?)`)
			queryParam := "%" + query + "%"
			*args = append(*args, queryParam, queryParam)
		}
	}

	if filter.OnlyLikedByUserID != nil {
		*where = append(*where, `EXISTS (SELECT 1 FROM "reactions" "r2" WHERE "r2"."post_id" = "p"."id" AND "r2"."type" = 'like' AND "r2"."user_id" = ?)`)
		*args = append(*args, *filter.OnlyLikedByUserID)
	}
}

func (s *Storage) buildListPostsQuery(filter *model.PostFilter) (SelectContext, []any) {

	if filter == nil {
		filter = &model.PostFilter{}
	}

	Table := `"posts" "p"`
	Fields := aliasColumns("p", model.PostsColumns, nil)
	Joins := []string{}
	GroupBy := []string{}
	Where := []string{}
	args := []any{}

	if filter.ShouldIncludeAuthor() {
		appendPostAuthorSelection(&Fields, &Joins)
	}

	if filter.ShouldIncludeReactionSummary() {
		appendPostReactionSummarySelection(&Fields, &Joins, &GroupBy, filter.ShouldIncludeComments())
	}

	appendPostCriteriaFilter(s.log, filter, &Where, &args)

	return SelectContext{
		Fields:  strings.Join(Fields, ", "),
		Table:   Table,
		Joins:   strings.Join(Joins, " "),
		Where:   strings.Join(Where, " AND "),
		GroupBy: strings.Join(GroupBy, ", "),
		OrderBy: postRankingOrderBy,
		Limit:   "",
	}, args
}

var PostTitleExistsError = fmt.Errorf("a post with the same title already exists")

func (s *Storage) CreatePost(ctx context.Context, post model.Post) (model.Post, error) {
	if post.UserID == nil {
		return model.Post{}, fmt.Errorf("author_id is required")
	}

	insert := InsertContext{
		Table:     `"posts"`,
		Fields:    `"author_id", "title", "slug", "body"`,
		Values:    `(?, ?, ?, ?)`,
		Returning: `"id", "author_id", "title", "slug", "body"`,
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to begin transaction: %w", err)
	}

	query, err := insert.Render()
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to render insert query: %w", err)
	}

	defer func() {
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				s.log.Error("failed to rollback transaction", "error", rbErr)
			}
			s.log.Debug("transaction rolled back due to error", "error", err)
		} else {
			if cmErr := tx.Commit(); cmErr != nil {
				s.log.Error("failed to commit transaction", "error", cmErr)
			}
			s.log.Debug("transaction committed successfully")
		}
	}()

	s.log.Debug("executing CreatePost", "query", query, "args", []any{*post.UserID, post.Title, post.Slug, post.Body})
	row := tx.QueryRowContext(ctx, query, *post.UserID, post.Title, post.Slug, post.Body)

	s.log.Debug("post inserted, scanning result")
	if err := row.Scan(&post.ID, &post.UserID, &post.Title, &post.Slug, &post.Body); err != nil {
		// If scanning fails, and the error is due to "UNIQUE constraint failed: post.slug"
		// return a PostTitleExistsError
		if strings.Contains(err.Error(), "UNIQUE constraint failed: posts.slug") {
			return model.Post{}, PostTitleExistsError
		}

		return model.Post{}, fmt.Errorf("failed to scan inserted post: %w", err)

	}

	s.log.Debug("inserted post scanned successfully, inserting categories", "post", post)

	categories, err := s.AddCategoriesToPost(ctx, tx, *post.ID, post.Categories)
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to add categories to post: %w", err)
	}
	post.Categories = categories

	return post, nil // There is still a chance that the transaction will fail to commit!
}

func (s *Storage) RetrievePost(ctx context.Context, id *int64, slug *string, includeRelated *bool) (model.Post, error) {

	posts, err := s.ListPosts(ctx, &model.PostFilter{
		ID:             id,
		Slug:           slug,
		IncludeRelated: includeRelated,
	})
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to fetch post: %w", err)
	}

	if len(posts) == 0 {
		return model.Post{}, fmt.Errorf("post not found")
	}

	return posts[0], nil
}

func (s *Storage) UpdatePost(ctx context.Context, post model.Post) (model.Post, error) {
	logger := s.log.With("op", "Storage.UpdatePost")

	if post.ID == nil {
		return model.Post{}, fmt.Errorf("post ID is required for update")
	}

	updateCtx := UpdateContext{
		Table:     `"posts"`,
		Set:       `"title" = ?, "slug" = ?, "body" = ?`,
		Where:     `"id" = ?`,
		Returning: `"title", "slug", "body"`,
	}

	updateQ, err := updateCtx.Render()
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to render update query: %w", err)
	}

	deleteCategoriesCtx := DeleteContext{
		Table: `"post_categories"`,
		Where: `"post_id" = ?`,
	}
	deleteCategoriesQ, err := deleteCategoriesCtx.Render()
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to render delete categories query: %w", err)
	}

	err = s.withTx(ctx, func(tx *sql.Tx) error {
		data := tx.QueryRowContext(ctx, updateQ, post.Title, post.Slug, post.Body, *post.ID)
		if err := data.Scan(&post.Title, &post.Slug, &post.Body); err != nil {
			return fmt.Errorf("failed to scan updated post: %w", err)
		}

		result, err := tx.ExecContext(ctx, deleteCategoriesQ, *post.ID)
		if err != nil {
			return fmt.Errorf("failed to delete post categories: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		logger.Debug("Removed categories from post", "postID", *post.ID, "rowsAffected", rowsAffected)

		logger.Debug("Adding new categories", "postID", *post.ID, "categories", *post.Categories)
		categories, err := s.AddCategoriesToPost(ctx, tx, *post.ID, post.Categories)
		if err != nil {
			return fmt.Errorf("failed to update post categories: %w", err)
		}

		logger.Debug("new categories", "categories", *categories)
		post.Categories = categories
		return nil
	})
	if err != nil {
		return model.Post{}, err
	}

	// Always reload categories from DB after update
	categoriesByPostID, err := s.listCategoriesByPostIDs(ctx, []int64{*post.ID})
	if err != nil {
		return model.Post{}, fmt.Errorf("failed to reload categories after update: %w", err)
	}
	emptyCategories := []model.Category{}
	if cats, ok := categoriesByPostID[*post.ID]; ok {
		post.Categories = &cats
	} else {
		post.Categories = &emptyCategories
	}

	return post, nil
}

func (s *Storage) DeletePost(ctx context.Context, postID int64) error {
	delete := DeleteContext{
		Table: `"posts"`,
		Where: `"id" = ?`,
	}

	query, err := delete.Render()
	if err != nil {
		return fmt.Errorf("failed to render delete query: %w", err)
	}

	_, err = s.db.ExecContext(ctx, query, postID)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	return nil
}

func (s *Storage) ListPosts(ctx context.Context, filter *model.PostFilter) ([]model.Post, error) {
	if filter == nil {
		filter = &model.PostFilter{}
	}

	var posts []model.Post

	postsQuery, args := s.buildListPostsQuery(filter)

	sql, err := postsQuery.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render SQL query: %w", err)
	}

	s.log.Debug("executing ListPosts query", "query", sql, "args", args)

	rows, err := s.db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p model.Post
		scanTargets := []any{&p.ID, &p.UserID, &p.Title, &p.Slug, &p.Body, &p.CreatedAt}

		if filter.ShouldIncludeAuthor() {
			author := &model.User{}
			p.Author = author
			scanTargets = append(scanTargets, &author.ID, &author.Email, &author.Username, &author.CreatedAt, &author.ProfileEmoji)
		}

		if filter.ShouldIncludeReactionSummary() {
			reactionSummary := &model.ReactionSummary{}
			p.ReactionSummary = reactionSummary
			scanTargets = append(scanTargets, &reactionSummary.Likes, &reactionSummary.Dislikes, &reactionSummary.Views, &reactionSummary.CommentsCount)
		}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, fmt.Errorf("failed to scan post row: %w", err)
		}

		posts = append(posts, p)
	}

	s.log.Debug("Fetched posts", "len", len(posts))

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over post rows: %w", err)
	}

	if len(posts) == 0 {
		return posts, nil
	}

	postIDs := collectPostIDs(posts)

	if filter.ShouldIncludeCategories() {
		categoriesByPostID, err := s.listCategoriesByPostIDs(ctx, postIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to list categories for posts: %w", err)
		}

		for i := range posts {
			emptyCategories := []model.Category{}
			posts[i].Categories = &emptyCategories

			if posts[i].ID == nil {
				continue
			}

			if categories, ok := categoriesByPostID[*posts[i].ID]; ok {
				posts[i].Categories = &categories
			}
		}
	}

	if filter.ShouldIncludeReactions() {
		reactionsByPostID, err := s.listReactionsByPostIDs(ctx, postIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to list reactions for posts: %w", err)
		}

		for i := range posts {
			emptyReactions := []model.Reaction{}
			posts[i].Reactions = &emptyReactions

			if posts[i].ID == nil {
				continue
			}

			if reactions, ok := reactionsByPostID[*posts[i].ID]; ok {
				posts[i].Reactions = &reactions
			}
		}
	}

	if filter.ShouldIncludeComments() {

		commentsByPostID, err := s.listCommentsByPostIDs(ctx, filter, postIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to list comments for posts: %w", err)
		}

		for i := range posts {
			emptyComments := []model.Comment{}
			posts[i].Comments = &emptyComments

			if posts[i].ID == nil {
				continue
			}

			if comments, ok := commentsByPostID[*posts[i].ID]; ok {
				posts[i].Comments = &comments
			}

			if posts[i].ReactionSummary != nil {
				posts[i].ReactionSummary.CommentsCount = len(*posts[i].Comments)
			}
		}
	}

	return posts, nil
}

func (s *Storage) ListCategories(ctx context.Context) ([]model.Category, error) {

	categoriesQuery := SelectContext{
		Fields:  "id, name, slug",
		Table:   `"categories" "c"`,
		Joins:   "",
		Where:   "",
		GroupBy: "",
		OrderBy: `"c"."id"`,
		Limit:   "",
	}

	sql, err := categoriesQuery.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render SQL query: %w", err)
	}

	s.log.Debug("executing ListCategories query", slog.String("query", sql))

	rows, err := s.db.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer rows.Close()

	var categories []model.Category

	for rows.Next() {
		var c model.Category
		scanTargets := []any{&c.ID, &c.Name, &c.Slug}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, fmt.Errorf("failed to scan category row: %w", err)
		}

		categories = append(categories, c)
	}

	s.log.Debug("Fetched categories", slog.Int("len", len(categories)))

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over post rows: %w", err)
	}

	return categories, nil
}

func (s *Storage) AddCategoriesToPost(ctx context.Context, ex Executor, postID int64, categories *[]model.Category) (*[]model.Category, error) {
	logger := s.log.With("op", "Storage.AddCategoriesToPost")

	if categories == nil || len(*categories) == 0 {
		return nil, nil
	}

	values := make([]string, len(*categories))
	args := make([]any, len(*categories)*2)

	for i, category := range *categories {
		values[i] = "(?, ?)"
		args[i*2] = postID
		args[i*2+1] = category.ID
	}

	insertctx := InsertContext{
		Table:     `"post_categories"`,
		Fields:    `"post_id", "category_id"`,
		Values:    strings.Join(values, ", "),
		Returning: "post_id, category_id",
	}

	insertq, err := insertctx.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render insert query: %w", err)
	}

	logger.Debug("Executing AddCategoriesToPost", "query", insertq, "args", args)
	result, err := ex.ExecContext(ctx, insertq, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute insert query: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}
	logger.Debug("Added categories to post", "postID", postID, "rowsAffected", rowsAffected)

	selectctx := SelectContext{
		Fields: `"c"."id", "c"."name", "c"."slug"`,
		Table:  `"categories" "c"`,
		Joins:  `JOIN "post_categories" "pc" ON "pc"."category_id" = "c"."id"`,
		Where:  `pc.post_id = ?`,
	}

	selectq, err := selectctx.Render()
	if err != nil {
		return nil, fmt.Errorf("failed to render select query: %w", err)
	}

	logger.Debug("Executing select query for post categories", "query", selectq, "postID", postID)
	rows, err := ex.QueryContext(ctx, selectq, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute select query: %w", err)
	}
	defer rows.Close()

	*categories = make([]model.Category, 0, len(*categories))

	for rows.Next() {
		var category model.Category
		scanTargets := []any{&category.ID, &category.Name, &category.Slug}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, fmt.Errorf("failed to scan inserted category row: %w", err)
		}

		*categories = append(*categories, category)
	}

	logger.Debug("Fetched categories for post", "postID", postID, "categories", *categories)

	return categories, nil
}
