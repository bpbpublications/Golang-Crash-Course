package main

import "fmt"

func fetchData(api string, ch chan string) {
	ch <- fmt.Sprintf("Data from %s", api)
}

func main() {
	apis := []string{"API1", "API2"}
	ch := make(chan string)

	for _, api := range apis {
		go fetchData(api, ch)
	}

	for range apis {
		fmt.Println(<-ch)
	}
}
