package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /hello/{name}",
		func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			fmt.Fprintf(w, "Hello, %s!", name)
		})

	log.Println("Server listening on: 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
