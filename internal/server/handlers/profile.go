package handlers

import (
	"forum/internal/forum"
	"forum/internal/lib/logger/sl"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
)

var profileEmojiOptions = []string{"👑", "🦁", "📚", "✍️", "🔥", "🌞", "⭐", "🪶"}

func HandleProfile(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleProfile"
		log := log.With(slog.String("op", op))

		data := make(map[string]any)

		slug := r.PathValue("username")
		profile, err := f.UserProfile(r.Context(), slug)
		if err != nil {
			log.Error("failed to get profile by username", slog.String("username", slug), sl.Err(err))
			data["Message"] = "We don't seem to have user with such username."
			RenderPage(log, w, r, f, "pages/404.html", http.StatusNotFound, "Not Found | Literary Lions", data)
			return
		}

		data["Profile"] = profile

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		data["CanEdit"] = canEditProfile(&profile.User.ID, isAuthenticated, authUser.UserID)

		RenderPage(log, w, r, f, "pages/profile.html", http.StatusOK, profile.User.Username+" | Literary Lions", data)
	})
}

func HandleGetUpdateProfile(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleProfile"
		log := log.With(slog.String("op", op))

		data := make(map[string]any)

		slug := r.PathValue("username")
		profile, err := f.UserProfile(r.Context(), slug)
		if err != nil {
			log.Error("failed to get profile by username", slog.String("username", slug), sl.Err(err))
			data["Message"] = "We don't seem to have user with such username."
			RenderPage(log, w, r, f, "pages/404.html", http.StatusNotFound, "Not Found | Literary Lions", data)
			return
		}

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditProfile(&profile.User.ID, isAuthenticated, authUser.UserID) {
			log.Warn("user attempted to update a profile they don't own", "userID", authUser.UserID, "profileUserID", profile.User.ID)
			http.Error(w, "You don't have permission to edit this profile", http.StatusForbidden)
			return
		} else {
			data["CanEdit"] = true
		}

		data["Profile"] = profile
		data["EmojiOptions"] = profileEmojiOptions

		log.Debug("Handling update profile", slog.Any("profile", profile))

		RenderPage(log, w, r, f, "pages/profile-edit.html", http.StatusOK, "Edit "+profile.User.Username+"'s Profile | Literary Lions", data)
	})
}

func HandlePostUpdateProfileAbout(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandlePostUpdatePost"
		log := log.With(slog.String("op", op))

		data := make(map[string]any)

		slug := r.PathValue("username")
		profile, err := f.UserProfile(r.Context(), slug)
		if err != nil {
			log.Error("failed to get profile by username", slog.String("username", slug), sl.Err(err))
			data["Message"] = "We don't seem to have user with such username."
			RenderPage(log, w, r, f, "pages/404.html", http.StatusNotFound, "Not Found | Literary Lions", data)
			return
		}

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditProfile(&profile.User.ID, isAuthenticated, authUser.UserID) {
			log.Warn("user attempted to update a profile they don't own", "userID", authUser.UserID, "profileUserID", profile.User.ID)
			http.Error(w, "You don't have permission to edit this profile", http.StatusForbidden)
			return
		} else {
			data["CanEdit"] = true
		}

		log.Debug("Handling update profile", slog.String("username", slug))

		about := r.FormValue("about")

		if err := f.UpdateUserAbout(r.Context(), authUser.UserID, about); err != nil {
			log.Error("failed to update profile about", slog.Int64("userID", authUser.UserID), slog.String("about", about), sl.Err(err))
			http.Error(w, "Failed to update profile about", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/profile/"+slug, http.StatusSeeOther)
	})
}

func HandlePostUpdateProfileEmoji(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandlePostUpdatePost"
		log := log.With(slog.String("op", op))

		data := make(map[string]any)

		slug := r.PathValue("username")
		profile, err := f.UserProfile(r.Context(), slug)
		if err != nil {
			log.Error("failed to get profile by username", slog.String("username", slug), sl.Err(err))
			data["Message"] = "We don't seem to have user with such username."
			RenderPage(log, w, r, f, "pages/404.html", http.StatusNotFound, "Not Found | Literary Lions", data)
			return
		}

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditProfile(&profile.User.ID, isAuthenticated, authUser.UserID) {
			log.Warn("user attempted to update a profile they don't own", "userID", authUser.UserID, "profileUserID", profile.User.ID)
			http.Error(w, "You don't have permission to edit this profile", http.StatusForbidden)
			return
		} else {
			data["CanEdit"] = true
		}

		log.Debug("Handling update profile", slog.String("username", slug))

		emoji := r.FormValue("profile_emoji")

		// If no emoji was selected, we can safely ignore the update and redirect back.
		if emoji == "" {
			http.Redirect(w, r, "/profile/"+slug, http.StatusSeeOther)
			return
		}

		if err := f.UpdateUserProfileEmoji(r.Context(), authUser.UserID, emoji); err != nil {
			log.Error("failed to update ProfileEmoji", slog.Int64("userID", authUser.UserID), slog.String("emoji", emoji), sl.Err(err))
			http.Error(w, "Failed to update ProfileEmoji", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/profile/"+slug, http.StatusSeeOther)
	})
}
