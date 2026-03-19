package main

import (
	"fmt"
	"forum/config"
	"forum/db"
	"html/template"
	"log/slog"
	"net/http"
	"os"
)

func main() {

	if err := db.Init(); err != nil {
		slog.Error("failed to initialize database", "err", err)
		os.Exit(1)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		tmpl, err := template.ParseFiles("./templates/layout.html", "./templates/pages/home.html")
		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			return
		}
		tmpl.ExecuteTemplate(w, "layout", struct {
			Title string
			Posts []string
		}{Title: "Literary Lions", Posts: []string{"Post 1", "Post 2", "Post 3"}})
	})

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	slog.Info(fmt.Sprintf("Starting server on %s", config.Address))
	http.ListenAndServe(config.Address, nil)
}
