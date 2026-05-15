package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	data := map[string]string{"Name": "Alice", "City": "Wonderland"}
	jsonData, _ := json.Marshal(data)
	fmt.Println(string(jsonData))
}
