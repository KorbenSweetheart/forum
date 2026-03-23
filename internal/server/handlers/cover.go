package handlers

import "net/http"

func HandleCover(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./templates/pages/cover.html")
}
