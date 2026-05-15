package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Go Web Server has started!")
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Server is running on default port 8080...")
	http.ListenAndServe(":8080", nil)
}
