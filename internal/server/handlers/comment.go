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
			http.Error(w, "invalid comment id", http.StatusBadRequest)
			return
		}

		user, ok := middleware.GetUser(r.Context())
		if !ok {
			http.Redirect(w, r, "/login?next="+r.URL.Path, http.StatusSeeOther)
			return
		}

		postSlug, err := f.ToggleCommentReaction(r.Context(), user.UserID, commentID, reactionType)
		if err != nil {
			if errors.Is(err, forum.ErrInvalidReaction) {
				http.Error(w, "invalid reaction", http.StatusBadRequest)
				return
			}
			if errors.Is(err, forum.ErrCommentNotFound) {
				http.Error(w, "comment not found", http.StatusNotFound)
				return
			}

			log.Error("failed to toggle comment reaction", "error", err)
			http.Error(w, "failed to submit reaction", http.StatusInternalServerError)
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
			http.Error(w, "invalid post ID", http.StatusBadRequest)
			return
		}

		var commentId *int64
		if sCommentID != "" {
			cid, err := strconv.ParseInt(sCommentID, 10, 64)
			if err != nil {
				log.Debug("invalid parentCommentID", slog.Any("error", err))
				http.Error(w, "invalid parent comment ID", http.StatusBadRequest)
				return
			}
			commentId = &cid
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !isAuthenticated {
			log.Warn("unauthenticated user attempted to add a comment")
			http.Error(w, "unauthenticated user", http.StatusUnauthorized)
			return
		}

		trimmed := strings.TrimSpace(comment)
		if trimmed == "" {
			http.Error(w, "Comment cannot be empty.", http.StatusBadRequest)
			return
		}

		cmnt, err := f.AddComment(r.Context(), postID, user.UserID, commentId, trimmed)
		if err != nil {
			log.Debug("failed to add comment", slog.Any("error", err))
			// Custom error for depth/parent/validation
			if errors.Is(err, forum.ErrCommentDepth) || errors.Is(err, forum.ErrCommentParent) {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			http.Error(w, "failed to add comment", http.StatusInternalServerError)
			return
		}

		if cmnt.ID == nil {
			log.Error("comment created without ID")
			http.Error(w, "failed to add comment", http.StatusInternalServerError)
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
			http.Error(w, "unauthenticated user", http.StatusUnauthorized)
			return
		}

		// Only allow author to delete
		err = f.RemoveComment(r.Context(), commentId, user.UserID)
		if err != nil {
			log.Debug("failed to remove comment", slog.Any("error", err))
			if errors.Is(err, forum.ErrNotCommentAuthor) {
				http.Error(w, "You can only delete your own comment.", http.StatusForbidden)
				return
			}
			http.Error(w, "failed to remove comment", http.StatusInternalServerError)
			return
		}

		if ref := r.Referer(); ref != "" {
			http.Redirect(w, r, ref, http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	})
}
