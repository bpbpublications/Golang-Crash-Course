package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func userHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["userId"]
	fmt.Fprintf(w, "User ID: %s", userID)
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/user/{userId}", userHandler).Methods("GET")

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
