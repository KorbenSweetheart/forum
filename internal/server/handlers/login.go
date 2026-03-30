package handlers

import (
	"errors"
	"forum/config"
	"forum/internal/forum"
	"forum/internal/lib/logger/sl"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

func HandleLogin(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleLogin"
		log := log.With(slog.String("op", op))

		switch r.Method {
		case http.MethodGet:
			// template.Render(log, w, "pages/login.html", http.StatusOK, nil)
			_, ok := middleware.GetUser(r.Context())
			if ok {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			nextURL := r.URL.Query().Get("next")

			data := map[string]any{
				"NextURL": nextURL,
			}

			RenderPage(log, w, r, f, "pages/login.html", http.StatusOK, PageMeta{
				Title: "Login Page | Literary Lions",
			}, data)
			return
		case http.MethodPost:
			_, ok := middleware.GetUser(r.Context())
			if ok {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			email, pw := r.FormValue("email"), r.FormValue("password")
			sess, err := f.Login(r.Context(), email, pw)
			if err != nil {
				if errors.Is(err, model.ErrInvalidCreds) {
					data := map[string]any{
						"SubmittedEmail": email,
						"LoginError":     "Please enter a valid credentials.",
					}

					log.Debug("login failed: invalid credentials", slog.String("email", email), slog.String("password", pw), sl.Err(err))

					RenderPage(log, w, r, f, "pages/login.html", http.StatusUnauthorized, PageMeta{
						Title: "Login Page | Literary Lions",
					}, data)
					return
				}
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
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

			log.Info("cookies set successfully")

			log.Debug("retriving next url")

			nextURL := r.FormValue("next")
			parsedURL, err := url.Parse(nextURL)
			if err != nil || parsedURL.Host != "" || parsedURL.Scheme != "" || !strings.HasPrefix(parsedURL.Path, "/") {
				nextURL = "/" // Safe fallback
			} else {
				nextURL = parsedURL.String()
			}

			log.Debug("redirecting to next page: ", slog.String("nextURL", nextURL))

			http.Redirect(w, r, nextURL, http.StatusSeeOther)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
