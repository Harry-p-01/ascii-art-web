package main

import (
	"fmt"
	"net/http"

	"ascii-art-web/handlers"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	input := "Hello world"
	asciiRes := handlers.HandleAsciiArtPost("thinkertoy", input)
	fmt.Fprintln(w, asciiRes)
}

func main() {
	http.HandleFunc("/ascii-art", rootHandler)

	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
