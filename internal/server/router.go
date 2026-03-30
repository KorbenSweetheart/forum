package server

import (
	"forum/config"
	"forum/internal/forum"
	"forum/internal/server/handlers"
	"forum/internal/server/middleware"
	"log/slog"
	"net/http"
)

type Router struct {
	log *slog.Logger
	f   *forum.Forum
}

func NewRouter(log *slog.Logger, f *forum.Forum) *Router {
	return &Router{
		log: log,
		f:   f,
	}
}

func (r *Router) Handler() http.Handler {
	rootMux := http.NewServeMux()

	// static and system routes go without any session checks
	fs := http.FileServer(http.Dir("./static"))
	rootMux.Handle("/static/", http.StripPrefix("/static/", fs))

	// if config.Environment == "development" {
	// 	rootMux.HandleFunc("GET /dev/reload", handlers.HandleDevReload(r.log))
	// }

	// Public router
	publicMux := http.NewServeMux()
	r.addPublicRoutes(publicMux)

	// Protected router
	protectedMux := http.NewServeMux()
	r.addProtectedRoutes(protectedMux)

	authMw := middleware.NewAuthMiddleware(r.log, r.f)
	protectedHandler := authMw(protectedMux)

	// Adding protected router to public with prefix /user/
	publicMux.Handle(config.AuthPrefix+"/", http.StripPrefix(config.AuthPrefix, protectedHandler))

	// Wrap everything with sessionLoader
	sessLoaderMW := middleware.NewSessionLoaderMiddleware(r.log, r.f)
	appHandler := middleware.Chain(publicMux, sessLoaderMW)
	rootMux.Handle("/", appHandler)

	reqIDMw := middleware.NewReqIDMiddleware(r.log)
	logMw := middleware.NewLoggingMiddleware(r.log)
	handler := middleware.Chain(rootMux, reqIDMw, logMw)

	return handler
}

func (r *Router) addPublicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /cover", handlers.HandleCover)
	mux.Handle("GET /{$}", handlers.HandleHome(r.log, r.f))
	mux.Handle("/register", handlers.HandleRegister(r.log, r.f))
	mux.Handle("/login", handlers.HandleLogin(r.log, r.f))
	mux.Handle("POST /logout", handlers.HandleLogout(r.log, r.f))

	mux.Handle("GET /post/{slug}", handlers.HandleGetPost(r.log, r.f))
}

func (r *Router) addProtectedRoutes(mux *http.ServeMux) {
	// IMPORTANT: in browser it will become /user/new-post
	mux.Handle("/new-post", handlers.HandleCreatePost(r.log, r.f))
	mux.Handle("/{slug}/edit", handlers.HandleUpdatePost(r.log, r.f))
}
