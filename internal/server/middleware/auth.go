package middleware

import (
	"context"
	"errors"
	"forum/internal/lib/logger/sl"
	"forum/internal/model"
	"forum/internal/server/httperror"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

type SessionProvider interface {
	ValidateSession(ctx context.Context, sessID string) (int64, string, error)
}

type contextKey string

const UserContextKey contextKey = "AuthUserData"

func NewSessionLoaderMiddleware(log *slog.Logger, provider SessionProvider) func(next http.Handler) http.Handler {
	log.With(slog.String("component", "middleware/SessionLoader"))

	log.Info("session loader middleware enabled")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_id")
			if err != nil {
				// no cookie == guest user
				next.ServeHTTP(w, r)
				return
			}

			// TODO: Add Redis or in-memory cache
			log.Debug("validating session")

			userID, username, err := provider.ValidateSession(r.Context(), cookie.Value)
			if err != nil {
				if errors.Is(err, model.ErrInvalidSession) {
					log.Debug("invalid or expired session, deleting cookie")
					http.SetCookie(w, &http.Cookie{
						Name:     "session_id",
						Value:    "",
						Path:     "/",
						MaxAge:   -1,
						HttpOnly: true,
					})
					log.Debug("cookie deleted, moving on")
					next.ServeHTTP(w, r)
					return
				}
				log.Error("session validation failed", sl.Err(err))
				httperror.Write(w, r, http.StatusInternalServerError, "Server Error", "Could not validate session.")
				return
			}

			user := model.AuthUser{
				UserID:      userID,
				Username:    username,
				ProfileSlug: strings.ToLower(username),
				SessID:      cookie.Value,
			}

			ctx := context.WithValue(r.Context(), UserContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func NewAuthMiddleware(log *slog.Logger, provider SessionProvider) func(next http.Handler) http.Handler {
	log.With(slog.String("component", "middleware/auth"))

	log.Info("auth middleware enabled")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			_, ok := GetUser(r.Context())
			if !ok {
				nextPath := r.RequestURI
				if r.Method != http.MethodGet {
					nextPath = "/"
					if ref := r.Referer(); ref != "" {
						if parsed, err := url.Parse(ref); err == nil && parsed.Path != "" {
							nextPath = parsed.Path
						}
					}
				}

				loginURL := "/login?next=" + url.QueryEscape(nextPath)

				log.Debug("redirecting to login page: ", slog.String("loginURL", loginURL))
				http.Redirect(w, r, loginURL, http.StatusSeeOther)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func GetUser(ctx context.Context) (model.AuthUser, bool) {
	user, ok := ctx.Value(UserContextKey).(model.AuthUser)
	return user, ok
}
