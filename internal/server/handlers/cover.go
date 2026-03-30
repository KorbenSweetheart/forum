package handlers

import (
	"forum/internal/template"
	"log/slog"
	"net/http"
)

func HandleCover(log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		template.RenderPage(log, w, r, "pages/cover.html", http.StatusOK, template.PageMeta{
			Title: "LIONS",
		}, nil)
	}
}
