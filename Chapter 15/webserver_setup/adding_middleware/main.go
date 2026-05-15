package main

import (
	"fmt"
	"net/http"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		fmt.Printf("Request: %s %s - %v\n", r.Method, r.URL.Path, duration)
	})
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Go Server!")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)

	loggedMux := loggingMiddleware(mux)
	http.ListenAndServe(":8080", loggedMux)
}
