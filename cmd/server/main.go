package main

import (
	"html/template"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// Render templates from ./static/templates/
		tmpl, err := template.ParseFiles(
		"./static/templates/layout.html",
		"./static/templates/pages/home.html")

		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			return
		}
		tmpl.ExecuteTemplate(w, "layout", struct {
			Title string
			Posts []string
		}{Title: "Literary Lions"})
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
    tmpl, err := template.ParseFiles(
        "./static/templates/layout.html",
        "./static/templates/pages/login.html",
    )
    if err != nil {
        http.Error(w, "Error loading template: "+err.Error(), http.StatusInternalServerError)
        return
    }

    tmpl.ExecuteTemplate(w, "layout", struct{ Title string }{Title: "Literary Lions"})
	})

		http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
    tmpl, err := template.ParseFiles(
        "./static/templates/layout.html",
        "./static/templates/pages/register.html",
    )
    if err != nil {
        http.Error(w, "Error loading template: "+err.Error(), http.StatusInternalServerError)
        return
    }

    tmpl.ExecuteTemplate(w, "layout", struct{ Title string }{Title: "Literary Lions"})
	})


	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Println("Starting server on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
