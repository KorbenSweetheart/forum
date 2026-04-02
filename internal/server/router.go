package server

import (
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
	mux := http.NewServeMux()

	// static and system routes go without any session checks
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.Handle("GET /cover", handlers.HandleCover(r.log, r.f))
	mux.Handle("GET /{$}", handlers.HandleHome(r.log, r.f))
	mux.Handle("/register", handlers.HandleRegister(r.log, r.f))
	mux.Handle("/login", handlers.HandleLogin(r.log, r.f))
	mux.Handle("POST /logout", handlers.HandleLogout(r.log, r.f))
	mux.Handle("GET /profile/{username}", handlers.HandleProfile(r.log, r.f))

	// Catch-all: styled 404 for any unregistered path
	mux.Handle("/", handlers.RenderNotFound(r.log, r.f))

	// Post detail route
	mux.Handle("GET /post/{slug}", handlers.HandleGetPost(r.log, r.f))

	// Authenticated routes
	authenticated := middleware.NewAuthMiddleware(r.log, r.f)
	mux.Handle("GET /profile", authenticated(handlers.HandleProfile(r.log, r.f)))
	mux.Handle("POST /profile", authenticated(handlers.HandleProfile(r.log, r.f)))
	mux.Handle("GET /post/new", authenticated(handlers.HandleGetNewPost(r.log, r.f)))
	mux.Handle("POST /post/new", authenticated(handlers.HandleCreateNewPost(r.log, r.f)))
	mux.Handle("GET /post/{slug}/edit", authenticated(handlers.HandleGetUpdatePost(r.log, r.f)))
	mux.Handle("GET /post/{slug}/comment/{commentID}", authenticated(handlers.HandleGetPostReply(r.log, r.f)))
	mux.Handle("POST /post/{slug}/edit", authenticated(handlers.HandlePostUpdatePost(r.log, r.f)))
	mux.Handle("POST /post/{slug}/delete", authenticated(handlers.HandleDeletePost(r.log, r.f)))
	mux.Handle("POST /post/{slug}/comment", authenticated(handlers.HandleComment(r.log, r.f)))
	mux.Handle("POST /posts/{slug}/like", authenticated(handlers.HandlePostLike(r.log, r.f)))
	mux.Handle("POST /posts/{slug}/dislike", authenticated(handlers.HandlePostDislike(r.log, r.f)))
	mux.Handle("POST /comments/{id}/like", authenticated(handlers.HandleCommentLike(r.log, r.f)))
	mux.Handle("POST /comments/{id}/dislike", authenticated(handlers.HandleCommentDislike(r.log, r.f)))
	mux.Handle("POST /comment/{id}/delete", authenticated(handlers.HandleDeleteComment(r.log, r.f)))

	mux.Handle("GET /profile/{username}/edit", authenticated(handlers.HandleGetUpdateProfile(r.log, r.f)))
	mux.Handle("POST /profile/{username}/edit/about", authenticated(handlers.HandlePostUpdateProfileAbout(r.log, r.f)))
	mux.Handle("POST /profile/{username}/edit/emoji", authenticated(handlers.HandlePostUpdateProfileEmoji(r.log, r.f)))

	requestID := middleware.NewReqIDMiddleware(r.log)
	logging := middleware.NewLoggingMiddleware(r.log)
	sessions := middleware.NewSessionLoaderMiddleware(r.log, r.f)
	handler := middleware.Chain(mux, requestID, logging, sessions)
	handler = wrapGracefulErrors(r.log, r.f, handler)

	return handler
}
