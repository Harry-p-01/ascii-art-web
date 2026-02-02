package handlers

import (
	"html/template"
	"log"
	"net/http"
)

// Template parsing once at startup
var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// Serve empty page if GET
		tmpl.Execute(w, nil)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	input := r.FormValue("text")
	banner := r.FormValue("banner")

	// Call your ASCII art logic
	asciiRes := getAsciiArt(banner, input)

	// Render template with result
	err := tmpl.Execute(w, asciiRes)
	if err != nil {
		log.Println("Error rendering template:", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
	}
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintln(w,"Hello world")
	http.ServeFile(w, r, "templates/index.html")
}
