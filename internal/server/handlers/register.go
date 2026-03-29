package handlers

import (
	"context"
	"errors"
	"forum/config"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type AccessProvider interface {
	Register(ctx context.Context, username, email, pw string) (model.User, error)
	Login(ctx context.Context, email, pw string) (model.Session, error)
}

func HandleRegister(log *slog.Logger, ap AccessProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleRegister"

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

			template.RenderPage(log, w, r, "pages/register.html", http.StatusOK, template.PageMeta{
				Title: "Register Page | Literary Lions",
			}, nil)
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
			_, err := ap.Register(r.Context(), username, email, password)
			if err != nil {

				errMessages := make(map[string]string)

				if errors.Is(err, model.ErrInvalidEmailFormat) {
					errMessages["Email"] = "Please enter a valid email address."
				}
				if errors.Is(err, model.ErrInvalidUsernameFormat) {
					errMessages["Username"] = "Please enter a valid username. 3-32 characters (a-zA-Z, 0-9, _, -)"
				}
				if errors.Is(err, model.ErrInvalidPassFormat) {
					errMessages["Password"] = "Your password must be at least 9 characters long."
				}
				if errors.Is(err, model.ErrUsernameIsTaken) {
					errMessages["Username"] = "That username is taken. Please choose another one."
				}
				if errors.Is(err, model.ErrEmailIsTaken) {
					errMessages["Email"] = "An account with this email already exists."
				}

				// TODO: add to map created above, not new one.
				data := map[string]any{
					"SubmittedEmail":    email,
					"SubmittedUsername": username,
					"Errors":            errMessages,
				}

				template.RenderPage(log, w, r, "pages/register.html", http.StatusBadRequest, template.PageMeta{
					Title: "Register Page | Literary Lions",
				}, data)
				return
			}

			// Login in or redirect to login upon successful registration
			log.Info("starting login in")

			sess, err := ap.Login(r.Context(), email, password)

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
			return
		}
	})
}
