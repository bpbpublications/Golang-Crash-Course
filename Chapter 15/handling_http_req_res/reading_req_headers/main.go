package main

import (
	"fmt"
	"net/http"
)

func headerHandler(w http.ResponseWriter, r *http.Request) {
	userAgent := r.Header.Get("User-Agent")
	fmt.Fprintf(w, "Your User-Agent: %s", userAgent)
}

func main() {
	http.HandleFunc("/headers", headerHandler)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)
}
