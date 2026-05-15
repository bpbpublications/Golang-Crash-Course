package main

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func jsonResponseHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{Status: "success", Message: "Data processed successfully"}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/response", jsonResponseHandler)
	http.ListenAndServe(":8080", nil)
}
