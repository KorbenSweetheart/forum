package middleware

import (
	"context"
	"errors"
	"forum/internal/storage"
	"log/slog"
	"net/http"
)

type SessionProvider interface {
	ValidateSession(ctx context.Context, sessID string) (int64, string, error)
}

type AuthUser struct {
	ID       int64
	Username string
}

type contextKey string

const UserContextKey contextKey = "authUser"

func NewAuthMiddleware(log *slog.Logger, provider SessionProvider) func(next http.Handler) http.Handler {
	log.With(
		slog.String("component", "middleware/auth"),
	)

	log.Info("auth middleware enabled")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			cookie, err := r.Cookie("session_id")
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized) // TODO: Redirect to login page instead of showing error
				return
			}

			log.Debug("validating session")

			userID, username, err := provider.ValidateSession(r.Context(), cookie.Value)
			if err != nil {
				log.Debug("unable to validate session")
				if errors.Is(err, storage.ErrInvalidSession) {
					log.Debug("invalid session, deleting expired cookie")
					// Delete the expired cookie
					http.SetCookie(w, &http.Cookie{
						Name:     "session_id",
						Value:    "",
						Path:     "/",
						MaxAge:   -1,
						HttpOnly: true,
					})
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}

				// log.Error("session validation failed", sl.Err(err))
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			log.Debug("session is valid")

			authUser := AuthUser{
				ID:       userID,
				Username: username,
			}

			// Inject the userID into the context
			ctx := context.WithValue(r.Context(), UserContextKey, authUser)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
