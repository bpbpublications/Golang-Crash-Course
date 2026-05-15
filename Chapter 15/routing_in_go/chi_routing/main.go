package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func userHandler(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	fmt.Fprintf(w, "User ID: %s", userID)
}

func main() {
	r := chi.NewRouter()
	r.Get("/user/{userId}", userHandler)

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
