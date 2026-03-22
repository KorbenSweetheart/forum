package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"forum/internal/forum"
	"forum/internal/lib/logger/sl"
	"forum/internal/model"
	"html/template"
	"log/slog"
	"net/http"
)

const SessionCookie = "session_id" // TODO: move somewhere else

type AccessProvider interface {
	Register(ctx context.Context, email, name, pw string) (model.User, error)
	Login(ctx context.Context, email, pw string) (model.Session, error)
}

type RegisterHandler struct {
	log *slog.Logger
	ap  AccessProvider
}

func NewRegisterHandler(log *slog.Logger, ap AccessProvider) *RegisterHandler {
	return &RegisterHandler{
		log: log,
		ap:  ap,
	}
}

func (h *RegisterHandler) GetHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(
		"./templates/layout.html",
		"./templates/pages/register.html",
	)
	if err != nil {
		http.Error(w, "Error loading template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "layout", struct{ Title string }{Title: "Literary Lions"})
}

func (h *RegisterHandler) PostHandler(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.register.Post"

	log := h.log.With(
		slog.String("op", op),
	)

	email := r.PostFormValue("email")
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")

	log.Info("starting registration")
	// Registration
	user, err := h.ap.Register(r.Context(), email, username, password)
	if err != nil {

		errorsMsgs := make([]string, 0)
		if errors.Is(err, forum.ErrUserAlreadyExists) {
			errorsMsgs = append(errorsMsgs, "Username already taken")
		}

		// Render
		tmpl, err := template.ParseFiles("./templates/layout.html", "./templates/pages/register.html")
		if err != nil {
			log.Error("failed parse template", sl.Err(err))
			http.Error(w, "Error loading template", http.StatusInternalServerError) // TODO: Implement template 5xx
			return
		}

		data := map[string]any{
			"Title":    fmt.Sprintf("%s Profile page | Literary Lions", user.Username),
			"Username": user.Username,
			"Errors":   errorsMsgs,
		}

		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
			log.Error("failed to render template", sl.Err(err))
			http.Error(w, "Error rendering template", http.StatusInternalServerError) // TODO: Implement template 5xx
			return
		}

		// slog.Info("buf", slog.String("buffer", buf.String()))

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest) // TODO: error status
		buf.WriteTo(w)
		return
	}

	// Login in or redirect to login upon successful registration
	log.Info("starting login in")

	sess, err := h.ap.Login(r.Context(), email, password)

	// Create cookie and add sessID to the value, expiration date as sess expiration_at
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    sess.ID,
		Expires:  sess.ExpiresAt,
		MaxAge:   0,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	log.Info("cookies set")

	// TODO: insert userID, Username into context

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
