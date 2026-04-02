package handlers

import (
	"fmt"
	"forum/internal/forum"
	"forum/internal/server/httperror"
	"log/slog"
	"net/http"
)

func defaultErrorTitle(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "Bad Request | Literary Lions"
	case http.StatusUnauthorized:
		return "Authentication Required | Literary Lions"
	case http.StatusForbidden:
		return "Forbidden | Literary Lions"
	case http.StatusNotFound:
		return "Not Found | Literary Lions"
	case http.StatusMethodNotAllowed:
		return "Method Not Allowed | Literary Lions"
	default:
		return "Server Error | Literary Lions"
	}
}

func defaultErrorMessage(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "The request could not be processed. Please check your input and try again."
	case http.StatusUnauthorized:
		return "You need to sign in to access this page."
	case http.StatusForbidden:
		return "You do not have permission to perform this action."
	case http.StatusNotFound:
		return "We couldn't find what you were looking for."
	case http.StatusMethodNotAllowed:
		return "This action is not allowed for this endpoint."
	default:
		return "Something went wrong on our side. Please try again shortly."
	}
}

func RenderErrorPage(log *slog.Logger, w http.ResponseWriter, r *http.Request, f *forum.Forum, statusCode int, message string) {
	if message == "" {
		message = defaultErrorMessage(statusCode)
	}

	pageData := map[string]any{
		"StatusCode": statusCode,
		"Message":    message,
	}

	tmplName := "pages/error.html"
	title := defaultErrorTitle(statusCode)

	defer func() {
		if rec := recover(); rec != nil {
			log.Error("panic while rendering error page", slog.Any("panic", rec), slog.Int("status", statusCode))
			httperror.Write(w, r, http.StatusInternalServerError, "Server Error", defaultErrorMessage(http.StatusInternalServerError))
		}
	}()

	RenderPage(log, w, r, f, tmplName, statusCode, title, pageData)
}

func RenderMethodNotAllowed(log *slog.Logger, w http.ResponseWriter, r *http.Request, f *forum.Forum) {
	RenderErrorPage(log, w, r, f, http.StatusMethodNotAllowed, fmt.Sprintf("Method %s is not allowed on this endpoint.", r.Method))
}

func RenderNotFound(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		RenderErrorPage(log, w, r, f, http.StatusNotFound, "")
	})
}
