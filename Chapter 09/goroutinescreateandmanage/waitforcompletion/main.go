package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Mark the goroutine as done
	fmt.Printf("Worker %d starting\n", id)
	fmt.Printf("Worker %d completed\n", id)
}

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1) // Increment the counter
		go worker(i, &wg)
	}
	wg.Wait() // Wait for all goroutines to complete
	fmt.Println("All workers completed")
}
