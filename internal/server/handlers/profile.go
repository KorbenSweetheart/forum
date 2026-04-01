package handlers

import (
	"forum/internal/forum"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
)

var profileEmojiOptions = []string{"👑", "🦁", "📚", "✍️", "🔥", "🌞", "⭐", "🪶"}

func HandleProfile(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleProfile"

		log := log.With(
			slog.String("op", op),
		)

		authUser, ok := middleware.GetUser(r.Context())
		if !ok {
			http.Redirect(w, r, "/login?next=/profile", http.StatusSeeOther)
			return
		}

		switch r.Method {
		case http.MethodGet:
			renderProfilePage(log, w, r, f, authUser.UserID)
		case http.MethodPost:
			if err := f.UpdateUserAbout(r.Context(), authUser.UserID, r.FormValue("about")); err != nil {
				log.Error("failed to update user about", "userID", authUser.UserID, "error", err)
				http.Error(w, "Failed to update profile", http.StatusInternalServerError)
				return
			}
			if emoji := r.FormValue("profile_emoji"); emoji != "" {
				if err := f.UpdateUserProfileEmoji(r.Context(), authUser.UserID, emoji); err != nil {
					log.Error("failed to update user profile emoji", "userID", authUser.UserID, "error", err)
					http.Error(w, "Failed to update profile", http.StatusInternalServerError)
					return
				}
			}
			http.Redirect(w, r, "/profile", http.StatusSeeOther)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func renderProfilePage(log *slog.Logger, w http.ResponseWriter, r *http.Request, f *forum.Forum, userID int64) {
	user, err := f.User(r.Context(), userID)
	if err != nil {
		log.Error("failed to load profile user", "userID", userID, "error", err)
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}

	ownPosts, err := f.ListPosts(r.Context(), &model.PostFilter{
		UserID: &userID,
	})
	if err != nil {
		log.Error("failed to load own posts", "userID", userID, "error", err)
		ownPosts = nil
	}

	about, err := f.UserAbout(r.Context(), userID)
	if err != nil {
		log.Error("failed to load profile about", "userID", userID, "error", err)
		about = ""
	}

	emoji, err := f.UserProfileEmoji(r.Context(), userID)
	if err != nil {
		log.Error("failed to load profile emoji", "userID", userID, "error", err)
		emoji = "👑"
	}

	commentCount, err := f.CountCommentsByUser(r.Context(), userID)
	if err != nil {
		log.Error("failed to count profile comments", "userID", userID, "error", err)
		commentCount = 0
	}

	data := map[string]any{
		"ProfileUser":  user,
		"PostCount":    len(ownPosts),
		"CommentCount": commentCount,
		"ProfileAbout": about,
		"ProfileEmoji": emoji,
		"EmojiOptions": profileEmojiOptions,
	}

	RenderPage(log, w, r, f, "pages/profile.html", http.StatusOK, user.Username+" | Profile", data)
}
