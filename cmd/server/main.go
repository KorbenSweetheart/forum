package main

import (
	"forum/db"
	"forum/log"
	"html/template"
	"net/http"
)

func main() {

	if err := db.Init(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// Render templates from ./templates/
		tmpl, err := template.ParseFiles("./templates/layout.html", "./templates/pages/home.html")
		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			return
		}
		tmpl.ExecuteTemplate(w, "layout", struct {
			Title string
			Posts []string
		}{Title: "Some other Forum", Posts: []string{"Post 1", "Post 2", "Post 3"}})
	})

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	log.Info("Starting server on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
