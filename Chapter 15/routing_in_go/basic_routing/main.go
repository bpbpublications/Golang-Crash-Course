package main

import (
	"fmt"
	"net/http"
)

func mainHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the Main Page!")
}

func testHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "This is the Test Page.")
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/test", testHandler)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
