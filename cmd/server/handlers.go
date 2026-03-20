package main

import (
	"bytes"
	"errors"
	"fmt"
	"forum/config"
	"forum/forum"
	"forum/internal/storage/sqlite"
	"html/template"
	"log/slog"
	"net/http"
	"os"
)

const SessionCookie = "session_id"

func InitForum() *forum.Forum {

	s, err := sqlite.New(config.DatabasePath)
	if err != nil {
		slog.Error("failed to init storage", slog.Any("error", err))
		os.Exit(1) // TODO change later
	}

	return forum.New(s)
}

var forumService = InitForum()

func GetRegisterHandler(w http.ResponseWriter, r *http.Request) {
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

func PostRegisterHandler(w http.ResponseWriter, r *http.Request) {

	email := r.PostFormValue("email")
	username := r.PostFormValue("username")
	password := r.PostFormValue("password")

	// Registration
	user, err := forumService.Register(r.Context(), email, username, password)
	if err != nil {

		errorsMsgs := make([]string, 0)
		if errors.Is(err, forum.ErrUserAlreadyExists) {
			errorsMsgs = append(errorsMsgs, "Username already taken")
		}

		// Render
		tmpl, err := template.ParseFiles("./templates/layout.html", "./templates/pages/register.html")
		if err != nil {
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

	sess, err := forumService.Login(r.Context(), email, password)

	// Create cookie and add sessID to the value, expiration date as sess expiration_at
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    sess.ID,
		Expires:  sess.ExpiresAt,
		MaxAge:   0,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
