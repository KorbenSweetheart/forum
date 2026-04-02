package handlers

import (
	"bytes"
	"forum/internal/forum"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"maps"
	"net/http"
)

func Render(log *slog.Logger, w http.ResponseWriter, tmplName string, statusCode int, data any) {
	tmpl, err := template.GetTemplate(tmplName)

	if err != nil {
		log.Error("Error loading template", slog.Any("error", err))
		// At this point, we can't render the template, so we just return a generic error message
		http.Error(w, "Error loading template", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Error("Error rendering template", slog.Any("error", err))
		http.Error(w, "Error rendering template", http.StatusInternalServerError) // TODO: Render error page
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	buf.WriteTo(w)
}

func commonData(r *http.Request, f *forum.Forum, title string) map[string]any {
	data := map[string]any{
		"Title":           title,
		"Request":         r,
		"IsAuthenticated": false,
	}

	if reqID, ok := r.Context().Value(middleware.RequestIDKey).(string); ok {
		data["RequestID"] = reqID
	}

	if user, ok := middleware.GetUser(r.Context()); ok {
		data["IsAuthenticated"] = true
		data["AuthUser"] = user
		// if emoji, err := f.UserProfileEmoji(r.Context(), user.UserID); err == nil {
		// 	data["AuthUserEmoji"] = emoji
		// } else {
		// 	data["AuthUserEmoji"] = "👑"
		// }
	}

	if categories, err := f.ListCategories(r.Context()); err == nil {
		data["Categories"] = categories
	}

	return data
}

func RenderPage(log *slog.Logger, w http.ResponseWriter, r *http.Request, f *forum.Forum, tmplName string, statusCode int, title string, pageData map[string]any) {
	data := commonData(r, f, title)
	maps.Copy(data, pageData)

	Render(log, w, tmplName, statusCode, data)
}
