package main

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Message string `json:"message"`
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := Response{Message: "Welcome to the Go API"}
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/json", jsonHandler)
	http.ListenAndServe(":8080", nil)
}
