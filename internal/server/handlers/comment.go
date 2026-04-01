package handlers

import (
	"fmt"
	"forum/internal/forum"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
	"strconv"
)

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

		cid, err := strconv.ParseInt(sCommentID, 10, 64)
		isReply := sCommentID != "" && err == nil
		var commentId *int64
		if isReply {
			commentId = &cid
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !isAuthenticated {
			log.Warn("unauthenticated user attempted to add a comment")
			http.Error(w, "unauthenticated user", http.StatusUnauthorized)
			return
		}

		cmnt, err := f.AddComment(r.Context(), postID, user.UserID, commentId, comment)
		if err != nil {
			log.Debug("failed to add comment", slog.Any("error", err))
			http.Error(w, "failed to add comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("/post/%s#comment-%d", postSlug, cmnt.ID), http.StatusSeeOther)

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

		_, isAuthenticated := middleware.GetUser(r.Context())
		if !isAuthenticated {
			log.Warn("unauthenticated user attempted to delete a comment")
			http.Error(w, "unauthenticated user", http.StatusUnauthorized)
			return
		}

		err = f.RemoveComment(r.Context(), commentId)
		if err != nil {
			log.Debug("failed to remove comment", slog.Any("error", err))
			http.Error(w, "failed to remove comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)

	})
}
