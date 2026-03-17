package main

import (
	"html/template"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// Render templates from ./static/templates/
		tmpl, err := template.ParseFiles("./static/templates/layout.html", "./static/templates/pages/home.html")
		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			return
		}
		tmpl.ExecuteTemplate(w, "layout", struct {
			Title string
			Posts []string
		}{Title: "Some other Forum", Posts: []string{"Post 1", "Post 2", "Post 3"}})
	})

	log.Println("Starting server on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
