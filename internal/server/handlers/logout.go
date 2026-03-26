package handlers

import (
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
)

func HandleLogout(log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleLogout"

		log := log.With(
			slog.String("op", op),
		)

		_, ok := middleware.GetUser(r.Context())
		if ok {
			log.Debug("deleting cookie")
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			log.Debug("cookie deleted")

			referer := r.Header.Get("Referer")
			if referer == "" {
				referer = "/" // Fallback to home if Referer is missing
			}
			log.Debug("redirecting back to referer", slog.String("referer", referer))
			http.Redirect(w, r, referer, http.StatusSeeOther)
		}

	})
}
