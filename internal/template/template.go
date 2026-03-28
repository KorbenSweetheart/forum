package template

import (
	"bytes"
	"forum/config"
	"forum/internal/server/middleware"
	"html/template"
	"log/slog"
	"net/http"
)

var tmpl map[string]*template.Template = make(map[string]*template.Template)

var getTemplate = getTemplateFunc()

type PageMeta struct {
	Title   string
	Heading string
}

func parseTemplate(tmplName string) (*template.Template, error) {
	return template.ParseFiles(
		"./templates/layout.html",
		"./templates/icons.html",
		"./templates/partials.html",
		"./templates/"+tmplName,
	)
}

func getTemplateFunc() func(string) (*template.Template, error) {
	if config.Environment == "production" {
		return func(tmplName string) (*template.Template, error) {
			// In production, parse templates once and cache them
			if tmpl[tmplName] == nil {
				t, err := parseTemplate(tmplName)
				if err != nil {
					return nil, err
				}
				tmpl[tmplName] = t
			}
			return tmpl[tmplName], nil
		}
	} else {
		return func(tmplName string) (*template.Template, error) {
			// In development, parse templates on each request for hot-reloading
			return parseTemplate(tmplName)
		}
	}

}

func Render(log *slog.Logger, w http.ResponseWriter, tmplName string, statusCode int, data any) {
	tmpl, err := getTemplate(tmplName)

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

func commonData(r *http.Request, meta PageMeta) map[string]any {
	data := map[string]any{
		"Title":           meta.Title,
		"Heading":         meta.Heading,
		"AuthPrefix":      config.AuthPrefix,
		"Path":            r.URL.Path,
		"IsAuthenticated": false,
	}

	if reqID, ok := r.Context().Value(middleware.RequestIDKey).(string); ok {
		data["RequestID"] = reqID
	}

	if user, ok := middleware.GetUser(r.Context()); ok {
		data["IsAuthenticated"] = true
		data["AuthUser"] = user
	}

	return data
}

func RenderPage(log *slog.Logger, w http.ResponseWriter, r *http.Request, tmplName string, statusCode int, meta PageMeta, pageData map[string]any) {
	data := commonData(r, meta)
	for key, value := range pageData {
		data[key] = value
	}

	Render(log, w, tmplName, statusCode, data)
}
