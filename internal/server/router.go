package server

import (
	"context"
	"forum/internal/model"
	"forum/internal/server/handlers"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
)

type AccessProvider interface {
	Register(ctx context.Context, email, name, pw string) (model.User, error)
	Login(ctx context.Context, email, pw string) (model.Session, error)
	ValidateSession(ctx context.Context, sessID string) (int64, string, error)
}

type Router struct {
	log *slog.Logger
	ap  AccessProvider
}

func NewRouter(log *slog.Logger, ap AccessProvider) *Router {
	return &Router{
		log: log,
		ap:  ap,
	}
}

func (r *Router) Handler() http.Handler {
	mux := http.NewServeMux()

	r.addRoutes(mux)

	auth := middleware.NewAuthMiddleware(r.log, r.ap)
	reqID := middleware.NewReqIDMiddleware(r.log)
	logMw := middleware.NewLoggingMiddleware(r.log)
	handler := middleware.Chain(mux, reqID, logMw, auth)
	return handler
}

func (r *Router) addRoutes(mux *http.ServeMux) {

	home := handlers.NewHomeHandler(r.log)
	register := handlers.NewRegisterHandler(r.log, r.ap)
	login := handlers.NewLoginHandler(r.log)

	mux.HandleFunc("GET /{$}", home.HomeHandler)
	mux.HandleFunc("GET /register", register.GetHandler)
	mux.HandleFunc("POST /register", register.PostHandler)
	mux.HandleFunc("GET /login", login.LoginHandler)
	// mux.HandleFunc("/", notFoundHandler.NotFound) // for custom 404 page

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
}
