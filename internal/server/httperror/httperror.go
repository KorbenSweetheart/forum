package httperror

import (
	"bytes"
	"fmt"
	"forum/internal/template"
	"html"
	"net/http"
	"net/url"
)

func defaultMessage(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "The request could not be processed. Please check your input and try again."
	case http.StatusUnauthorized:
		return "You need to sign in to access this page."
	case http.StatusForbidden:
		return "You do not have permission to perform this action."
	case http.StatusNotFound:
		return "The page you are looking for could not be found."
	case http.StatusMethodNotAllowed:
		return "The requested HTTP method is not allowed for this endpoint."
	default:
		return "Something went wrong on our side. Please try again shortly."
	}
}

func defaultTitle(statusCode int) string {
	text := http.StatusText(statusCode)
	if text == "" {
		return "Error"
	}
	return text
}

func ensureRequest(r *http.Request) *http.Request {
	if r != nil && r.URL != nil {
		return r
	}

	return &http.Request{URL: &url.URL{Path: "/"}}
}

func Write(w http.ResponseWriter, r *http.Request, statusCode int, title, message string) {
	if title == "" {
		title = defaultTitle(statusCode)
	}
	if message == "" {
		message = defaultMessage(statusCode)
	}

	req := ensureRequest(r)

	tmpl, err := template.GetTemplate("pages/error.html")
	if err != nil {
		writeFallbackHTML(w, statusCode, title, message)
		return
	}

	data := map[string]any{
		"Title":           title,
		"Request":         req,
		"IsAuthenticated": false,
		"StatusCode":      statusCode,
		"Message":         message,
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		writeFallbackHTML(w, statusCode, title, message)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	_, _ = w.Write(buf.Bytes())
}

func writeFallbackHTML(w http.ResponseWriter, statusCode int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	if title == "" {
		title = defaultTitle(statusCode)
	}
	_, _ = fmt.Fprintf(
		w,
		"<!doctype html><html><head><meta charset=\"utf-8\"><title>%d %s</title></head><body><h1>%d %s</h1><p>%s</p></body></html>",
		statusCode,
		html.EscapeString(title),
		statusCode,
		html.EscapeString(title),
		html.EscapeString(message),
	)
}
