package handlers

import (
	"forum/config"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type LoginHandler struct {
	log *slog.Logger
	ap  AccessProvider
}

func NewLoginHandler(log *slog.Logger, ap AccessProvider) *LoginHandler {
	return &LoginHandler{
		log: log,
		ap:  ap,
	}
}

// TODO:
// Open Redirect Protection: When using the ?next= redirect, always validate that the URL starts with /.
// If you don't, a hacker could send a link like forum.com/login?next=http://evil.com to steal credentials.

func (h *LoginHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		template.Render(h.log, w, "pages/login.html", http.StatusOK, nil)
	case http.MethodPost:
		email, pw := r.FormValue("email"), r.FormValue("password")
		sess, err := h.ap.Login(r.Context(), email, pw)
		if err != nil {
			h.log.Warn("login failed", "email", email, "password", pw, "error", err)
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// Create cookie and add sessID to the value, expiration date as sess expiration_at
		http.SetCookie(w, &http.Cookie{
			Name:     config.SessionCookie,
			Value:    sess.ID,
			Expires:  sess.ExpiresAt,
			MaxAge:   0,
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})

		h.log.Info("cookies set")

		// TODO: insert userID, Username into context

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
