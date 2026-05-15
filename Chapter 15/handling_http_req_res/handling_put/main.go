package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func putHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	body, _ := ioutil.ReadAll(r.Body)
	fmt.Fprintf(w, "Updated data: %s", string(body))
}

func main() {
	http.HandleFunc("/put", putHandler)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)
}
