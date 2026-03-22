package handlers

import (
	"html/template"
	"log/slog"
	"net/http"
)

type LoginHandler struct {
	log *slog.Logger
}

func NewLoginHandler(log *slog.Logger) *LoginHandler {
	return &LoginHandler{
		log: log,
	}
}

func (h *LoginHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles(
		"./templates/layout.html",
		"./templates/pages/login.html")

	if err != nil {
		http.Error(w, "Error loading template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "layout", struct{ Title string }{Title: "Literary Lions | Login Page"})
}
