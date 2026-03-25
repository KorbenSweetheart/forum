package server

import (
	"context"
	"forum/config"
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
	GetPostBySlug(ctx context.Context, slug string) (model.Post, error)
	CreatePost(ctx context.Context, title string, body string, userId int64) (model.Post, error)
	GetAllPosts(ctx context.Context) ([]model.Post, error)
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

	reqID := middleware.NewReqIDMiddleware(r.log)
	logMw := middleware.NewLoggingMiddleware(r.log)
	handler := middleware.Chain(mux, reqID, logMw)
	return handler
}

func (r *Router) addRoutes(mux *http.ServeMux) {

	home := handlers.NewHomeHandler(r.log, r.ap)
	register := handlers.NewRegisterHandler(r.log, r.ap)
	login := handlers.NewLoginHandler(r.log, r.ap)

	authMiddleWare := middleware.NewAuthMiddleware(r.log, r.ap)

	mux.HandleFunc("GET /{$}", home.HomeHandler)
	mux.HandleFunc("GET /cover", handlers.HandleCover)
	mux.HandleFunc("GET /register", register.GetHandler)
	mux.HandleFunc("POST /register", register.PostHandler)
	mux.HandleFunc("/login", login.LoginHandler)
	mux.Handle("GET /post/{slug}", handlers.HandleGetPost(r.log, r.ap))
	mux.Handle("/new-post", authMiddleWare(handlers.HandleCreatePost(r.log, r.ap)))

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	if config.Environment == "development" {
		// Dev-only: SSE endpoint for auto-reload on server restart.
		mux.HandleFunc("GET /dev/reload", handlers.HandleDevReload(r.log))
	}

}
