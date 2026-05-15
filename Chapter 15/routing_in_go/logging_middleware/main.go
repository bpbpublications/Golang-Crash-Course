package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("Request: %s %s - %v\n", r.Method, r.URL.Path, time.Since(start))
	})
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the Main Page!")
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler)
	r.Use(loggingMiddleware) // Attach middleware

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
