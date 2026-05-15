package main

import (
	"net/http"
)

// HelloHandler writes "Hello, world!" to the response
func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello, world!"))
}
