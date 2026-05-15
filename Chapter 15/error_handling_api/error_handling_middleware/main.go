package main

import (
	"log"
	"net/http"
)

// Error logging middleware
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Request: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, API is working!"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)

	loggedMux := loggingMiddleware(mux)
	http.ListenAndServe(":8080", loggedMux)
}
