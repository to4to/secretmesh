package main

import (
	"fmt"
	"net/http"

	"github.com/to4to/secretmesh/handlers"
)

func main() {
	http.HandleFunc("/health", handlers.Health)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Secret Mesh is Running!")
	})

	fmt.Println("Secret Mesh is Listening On http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server Error:", err)
	}
}
