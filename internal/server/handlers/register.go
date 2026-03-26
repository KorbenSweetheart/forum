package handlers

import (
	"context"
	"errors"
	"fmt"
	"forum/config"
	"forum/internal/forum"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type AccessProvider interface {
	Register(ctx context.Context, email, name, pw string) (model.User, error)
	Login(ctx context.Context, email, pw string) (model.Session, error)
}

func HandleRegister(log *slog.Logger, ap AccessProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.register"

		log := log.With(
			slog.String("op", op),
		)

		switch r.Method {
		case http.MethodGet:
			_, ok := middleware.GetUser(r.Context())
			if ok {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			template.Render(log, w, "pages/register.html", http.StatusOK, nil)
			return
		case http.MethodPost:
			_, ok := middleware.GetUser(r.Context())
			if ok {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			email := r.PostFormValue("email")
			username := r.PostFormValue("username")
			password := r.PostFormValue("password")

			log.Info("starting registration")
			// Registration
			user, err := ap.Register(r.Context(), email, username, password)
			if err != nil {

				// TODO: need to create helper to collect all possible errors
				// occured during input validation and return them at once.
				errorsMsgs := make([]string, 0)
				if errors.Is(err, forum.ErrUserAlreadyExists) {
					errorsMsgs = append(errorsMsgs, "Username already taken")
				}

				data := map[string]any{
					"Title":    fmt.Sprintf("%s Profile page | Literary Lions", user.Username),
					"Username": user.Username,
					"Errors":   errorsMsgs,
					"Prefix":   config.ProtectedPrefix,
				}

				template.Render(log, w, "pages/register.html", http.StatusBadRequest, data)
				return
			}

			// Login in or redirect to login upon successful registration
			log.Info("starting login in")

			sess, err := ap.Login(r.Context(), email, password)

			// Create cookie and add sessID to the value, expiration date as sess expiration_at
			http.SetCookie(w, &http.Cookie{
				Name:     config.SessionCookie,
				Value:    sess.ID,
				Expires:  sess.ExpiresAt,
				MaxAge:   0,
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})

			log.Info("cookies set")

			// TODO: insert userID, Username into context

			http.Redirect(w, r, "/", http.StatusSeeOther)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})
}
