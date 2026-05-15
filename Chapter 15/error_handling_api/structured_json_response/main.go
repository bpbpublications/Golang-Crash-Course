package main

import (
	"encoding/json"
	"net/http"
)

// Define an error response struct
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Function to send JSON error responses
func sendErrorResponse(w http.ResponseWriter, statusCode int, errMsg string) {
	w.WriteHeader(statusCode)
	response := ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: errMsg,
	}
	json.NewEncoder(w).Encode(response)
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, http.StatusMethodNotAllowed, "Only GET requests are allowed")
		return
	}

	sendErrorResponse(w, http.StatusNotFound, "Requested resource not found")
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
