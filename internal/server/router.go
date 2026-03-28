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

type ForumProvider interface {
	Register(ctx context.Context, email, name, pw string) (model.User, error)
	Login(ctx context.Context, email, pw string) (model.Session, error)
	ValidateSession(ctx context.Context, sessID string) (int64, string, error)
	GetPostBySlug(ctx context.Context, slug string) (model.Post, error)
	CreatePost(ctx context.Context, title string, body string, userId int64) (model.Post, error)
	GetAllPosts(ctx context.Context) ([]model.Post, error)
}

type Router struct {
	log *slog.Logger
	fp  ForumProvider
}

func NewRouter(log *slog.Logger, fp ForumProvider) *Router {
	return &Router{
		log: log,
		fp:  fp,
	}
}

func (r *Router) Handler() http.Handler {
	rootMux := http.NewServeMux()

	// static and system routes go without any session checks
	fs := http.FileServer(http.Dir("./static"))
	rootMux.Handle("/static/", http.StripPrefix("/static/", fs))

	// if config.Environment == "development" {
	// 	// Dev-only: SSE endpoint for auto-reload on server restart.
	// 	rootMux.HandleFunc("GET /dev/reload", handlers.HandleDevReload(r.log))
	// }

	// Public router
	publicMux := http.NewServeMux()
	r.addPublicRoutes(publicMux)

	// Protected router
	protectedMux := http.NewServeMux()
	r.addProtectedRoutes(protectedMux)

	authMw := middleware.NewAuthMiddleware(r.log, r.fp)
	protectedHandler := authMw(protectedMux)

	// Adding protected router to public with prefix /user/
	publicMux.Handle(config.AuthPrefix+"/", http.StripPrefix(config.AuthPrefix, protectedHandler))

	// Wrap everything with sessionLoader
	sessLoaderMW := middleware.NewSessionLoaderMiddleware(r.log, r.fp)
	appHandler := middleware.Chain(publicMux, sessLoaderMW)
	rootMux.Handle("/", appHandler)

	reqIDMw := middleware.NewReqIDMiddleware(r.log)
	logMw := middleware.NewLoggingMiddleware(r.log)
	handler := middleware.Chain(rootMux, reqIDMw, logMw)

	return handler
}

func (r *Router) addPublicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /cover", handlers.HandleCover)
	mux.Handle("GET /{$}", handlers.HandleHome(r.log, r.fp))
	mux.Handle("/register", handlers.HandleRegister(r.log, r.fp))
	mux.Handle("/login", handlers.HandleLogin(r.log, r.fp))
	mux.Handle("POST /logout", handlers.HandleLogout(r.log))

	mux.Handle("GET /post/{slug}", handlers.HandleGetPost(r.log, r.fp))
}

func (r *Router) addProtectedRoutes(mux *http.ServeMux) {
	// IMPORTANT: in browser it will become /user/new-post
	mux.Handle("/new-post", handlers.HandleCreatePost(r.log, r.fp))
}
