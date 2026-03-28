package handlers

import (
	"context"
	"forum/config"
	"forum/internal/lib/logger/sl"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type LoginProvider interface {
	Login(ctx context.Context, email, pw string) (model.Session, error)
}

// TODO:
// Open Redirect Protection: When using the ?next= redirect, always validate that the URL starts with /.
// If you don't, a hacker could send a link like forum.com/login?next=http://evil.com to steal credentials.

func HandleLogin(log *slog.Logger, lp LoginProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleLogin"

		log := log.With(
			slog.String("op", op),
		)

		switch r.Method {
		case http.MethodGet:
			// template.Render(log, w, "pages/login.html", http.StatusOK, nil)
			_, ok := middleware.GetUser(r.Context())
			if ok {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			data := map[string]any{
				"Title":           "Login Page | Literary Lions",
				"IsAuthenticated": ok,
				"AuthPrefix":      config.AuthPrefix,
			}

			template.Render(log, w, "pages/login.html", http.StatusOK, data)
			return
		case http.MethodPost:
			_, ok := middleware.GetUser(r.Context())
			if ok {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			email, pw := r.FormValue("email"), r.FormValue("password")
			sess, err := lp.Login(r.Context(), email, pw)
			if err != nil {
				log.Warn("login failed", slog.String("email", email), slog.String("password", pw), sl.Err(err))
				http.Error(w, "Invalid credentials", http.StatusUnauthorized)
				return
			}

			http.SetCookie(w, &http.Cookie{
				Name:     config.SessionCookie,
				Value:    sess.ID,
				Expires:  sess.ExpiresAt,
				MaxAge:   0,
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})

			log.Info("cookies set")

			http.Redirect(w, r, "/", http.StatusSeeOther)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
