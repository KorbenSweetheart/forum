package handlers

import (
	"context"
	"forum/config"
	"forum/internal/lib/logger/sl"
	"log/slog"
	"net/http"
)

type SessProvider interface {
	Logout(ctx context.Context, UUID string) error
}

func HandleLogout(log *slog.Logger, sp SessProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleLogout"
		log := log.With(slog.String("op", op))

		cookie, err := r.Cookie(config.SessionCookie)
		if err == nil && cookie.Value != "" {
			err := sp.Logout(r.Context(), cookie.Value)
			if err != nil {
				log.Error("failed to delete session from db", sl.Err(err))
				log.Debug("deleting cookie")
				http.SetCookie(w, &http.Cookie{
					Name:     config.SessionCookie,
					Value:    "",
					Path:     "/",
					MaxAge:   -1,
					HttpOnly: true,
					Secure:   true,
					SameSite: http.SameSiteStrictMode,
				})
				log.Debug("cookie deleted")
			} else {
				log.Debug("session deleted from db")
			}
		}

		log.Debug("deleting cookie")
		http.SetCookie(w, &http.Cookie{
			Name:     config.SessionCookie,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
		})
		log.Debug("cookie deleted")

		referer := r.Header.Get("Referer")
		if referer == "" {
			referer = "/"
		}

		log.Debug("redirecting back to referer", slog.String("referer", referer))
		http.Redirect(w, r, referer, http.StatusSeeOther)

	})
}
