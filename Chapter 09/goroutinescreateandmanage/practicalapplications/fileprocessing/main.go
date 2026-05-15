package main

import (
	"fmt"
	"sync"
)

func processFile(filename string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Processing file: %s\n", filename)
}

func main() {
	files := []string{"file1.txt", "file2.txt", "file3.txt"}
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Add(1)
		go processFile(file, &wg)
	}
	wg.Wait()
	fmt.Println("All files processed")
}
