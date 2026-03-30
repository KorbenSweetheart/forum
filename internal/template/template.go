package template

import (
	"forum/config"
	"html/template"
	"sync"
)

var (
	tmpl   map[string]*template.Template = make(map[string]*template.Template)
	tmplMu sync.RWMutex
)

func parseTemplate(tmplName string) (*template.Template, error) {
	return template.ParseFiles(
		"./templates/layout.html",
		"./templates/icons.html",
		"./templates/partials.html",
		"./templates/"+tmplName,
	)
}

// GetTemplate returns a parsed template, utilizing caching if in production mode.
func GetTemplate(tmplName string) (*template.Template, error) {
	if config.Environment == "production" {
		// In production, parse templates once and cache them
		tmplMu.RLock()
		t, exists := tmpl[tmplName]
		tmplMu.RUnlock()
		if exists {
			return t, nil
		}

		tmplMu.Lock()
		defer tmplMu.Unlock()

		// Double-check in case another goroutine just initialized it
		if t, exists := tmpl[tmplName]; exists {
			return t, nil
		}

		t, err := parseTemplate(tmplName)
		if err != nil {
			return nil, err
		}
		tmpl[tmplName] = t
		return t, nil
	} else {
		// In development, parse templates on each request for hot-reloading
		return parseTemplate(tmplName)
	}
}
