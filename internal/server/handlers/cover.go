package handlers

import (
	"forum/internal/forum"
	"log/slog"
	"net/http"
)

func HandleCover(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:     "cover-seen",
			Value:    "true",
			Path:     "/",
			MaxAge:   31536000, // 1 year
			HttpOnly: true,
		})
		RenderPage(log, w, r, f, "pages/cover.html", http.StatusOK, "LIONS", nil)
	})
}
