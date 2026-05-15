package main

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func errorHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusBadRequest)

	response := ErrorResponse{
		Error:   "Bad Request",
		Message: "Invalid input provided",
	}
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/error", errorHandler)
	http.ListenAndServe(":8080", nil)
}
