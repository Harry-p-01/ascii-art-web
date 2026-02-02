package main

import (
	"fmt"
	"net/http"

	"ascii-art-web/handlers"
)

func asciiArtrHandler(w http.ResponseWriter, r *http.Request) {
	input := "Hello world"
	asciiRes := handlers.HandleAsciiArtPost("thinkertoy", input)
	fmt.Fprintln(w, asciiRes)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintln(w,"Hello world")
	http.ServeFile(w, r, "templates/index.html")
}

func main() {
	http.HandleFunc("/",rootHandler)
	http.HandleFunc("/ascii-art", asciiArtrHandler)

	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
