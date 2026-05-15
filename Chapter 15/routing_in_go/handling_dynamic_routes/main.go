package main

import (
	"fmt"
	"net/http"
	"strings"
)

func userHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid user path", http.StatusBadRequest)
		return
	}
	userID := parts[2]
	fmt.Fprintf(w, "User ID: %s", userID)
}

func main() {
	http.HandleFunc("/user/", userHandler) // Matches /user/{id}

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
