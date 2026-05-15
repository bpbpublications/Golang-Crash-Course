package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, shutdown chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-shutdown:
			fmt.Printf("Worker %d shutting down\n", id)
			return
		default:
			fmt.Printf("Worker %d is running\n", id)
			time.Sleep(1 * time.Second)
		}
	}
}

func main() {
	var wg sync.WaitGroup
	shutdown := make(chan struct{}) // Signal channel

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, shutdown, &wg)
	}

	time.Sleep(5 * time.Second) // Simulate work
	fmt.Println("Broadcasting shutdown signal")
	close(shutdown) // Signal all workers to stop

	wg.Wait()
	fmt.Println("All workers have stopped")
}
