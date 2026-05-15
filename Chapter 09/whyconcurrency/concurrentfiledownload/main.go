package main

import (
	"fmt"
	"sync"
)

func download(url string, wg *sync.WaitGroup) {
	defer wg.Done() // Decrement the counter when the goroutine completes
	fmt.Printf("Downloading from %s\n", url)
}

func main() {
	urls := []string{"http://example.com/file1", "http://example.com/file2"}

	var wg sync.WaitGroup // Create a WaitGroup

	for _, url := range urls {
		wg.Add(1) // Increment the counter for each goroutine
		go download(url, &wg)
	}

	wg.Wait() // Wait for all Goroutines to complete
	fmt.Println("All downloads completed.")
}
