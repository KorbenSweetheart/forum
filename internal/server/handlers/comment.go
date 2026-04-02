package handlers

import (
	"errors"
	"fmt"
	"forum/internal/forum"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func handleCommentReaction(log *slog.Logger, f *forum.Forum, reactionType string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.handleCommentReaction"

		log := log.With(
			slog.String("op", op),
			slog.String("reactionType", reactionType),
		)

		commentIDRaw := r.PathValue("id")
		commentID, err := strconv.ParseInt(commentIDRaw, 10, 64)
		if err != nil {
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid comment ID.")
			return
		}

		user, _ := middleware.GetUser(r.Context())

		postSlug, err := f.ToggleCommentReaction(r.Context(), user.UserID, commentID, reactionType)
		if err != nil {
			if errors.Is(err, forum.ErrInvalidReaction) {
				RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid reaction type.")
				return
			}
			if errors.Is(err, forum.ErrCommentNotFound) {
				RenderErrorPage(log, w, r, f, http.StatusNotFound, "Comment not found.")
				return
			}

			log.Error("failed to toggle comment reaction", "error", err)
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to submit reaction.")
			return
		}

		if postSlug != "" {
			http.Redirect(w, r, "/post/"+postSlug+"#comment-"+commentIDRaw, http.StatusSeeOther)
			return
		}

		if ref := r.Referer(); ref != "" {
			http.Redirect(w, r, ref, http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
}

func HandleCommentLike(log *slog.Logger, f *forum.Forum) http.Handler {
	return handleCommentReaction(log, f, "like")
}

func HandleCommentDislike(log *slog.Logger, f *forum.Forum) http.Handler {
	return handleCommentReaction(log, f, "dislike")
}

func HandleComment(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleComment"

		log := log.With(
			slog.String("op", op),
		)

		sPostID, sCommentID, comment := r.FormValue("postID"), r.FormValue("parentCommentID"), r.FormValue("comment")
		postSlug := r.PathValue("slug")

		log.Debug("received comment submission", slog.String("postID", sPostID), slog.String("parentCommentID", sCommentID))

		postID, err := strconv.ParseInt(sPostID, 10, 64)
		if err != nil {
			log.Debug("invalid postID", slog.Any("error", err))
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid post ID.")
			return
		}

		var commentId *int64
		if sCommentID != "" {
			cid, err := strconv.ParseInt(sCommentID, 10, 64)
			if err != nil {
				log.Debug("invalid parentCommentID", slog.Any("error", err))
				RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid parent comment ID.")
				return
			}
			commentId = &cid
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !isAuthenticated {
			log.Warn("unauthenticated user attempted to add a comment")
			RenderErrorPage(log, w, r, f, http.StatusUnauthorized, "Please log in to post a comment.")
			return
		}

		trimmed := strings.TrimSpace(comment)
		if trimmed == "" {
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Comment cannot be empty.")
			return
		}

		cmnt, err := f.AddComment(r.Context(), postID, user.UserID, commentId, trimmed)
		if err != nil {
			log.Debug("failed to add comment", slog.Any("error", err))
			// Custom error for depth/parent/validation
			if errors.Is(err, forum.ErrCommentDepth) || errors.Is(err, forum.ErrCommentParent) {
				RenderErrorPage(log, w, r, f, http.StatusBadRequest, err.Error())
				return
			}
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to add comment.")
			return
		}

		if cmnt.ID == nil {
			log.Error("comment created without ID")
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to add comment.")
			return
		}

		http.Redirect(w, r, fmt.Sprintf("/post/%s#comment-%d", postSlug, *cmnt.ID), http.StatusSeeOther)

	})
}

func HandleDeleteComment(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleDeleteComment"

		log := log.With(
			slog.String("op", op),
		)

		sCommentID := r.PathValue("id")
		commentId, err := strconv.ParseInt(sCommentID, 10, 64)
		if err != nil {
			log.Debug("invalid commentId", slog.Any("error", err))
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !isAuthenticated {
			log.Warn("unauthenticated user attempted to delete a comment")
			RenderErrorPage(log, w, r, f, http.StatusUnauthorized, "Please log in to delete comments.")
			return
		}

		// Only allow author to delete
		err = f.RemoveComment(r.Context(), commentId, user.UserID)
		if err != nil {
			log.Debug("failed to remove comment", slog.Any("error", err))
			if errors.Is(err, forum.ErrNotCommentAuthor) {
				RenderErrorPage(log, w, r, f, http.StatusForbidden, "You can only delete your own comment.")
				return
			}
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to remove comment.")
			return
		}

		if ref := r.Referer(); ref != "" {
			http.Redirect(w, r, ref, http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	})
}
