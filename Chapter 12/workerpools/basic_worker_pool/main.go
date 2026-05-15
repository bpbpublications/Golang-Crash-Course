package main

import (
	"fmt"
	"sync"
	"time"
)

// Worker function
func worker(id int, tasks <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		fmt.Printf("Worker %d processing task %d\n", id, task)
		time.Sleep(time.Second) // Simulate work
	}
}

func main() {
	const numWorkers = 3
	const numTasks = 10

	tasks := make(chan int, numTasks)
	var wg sync.WaitGroup

	// Start workers
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, tasks, &wg)
	}

	// Enqueue tasks
	for t := 1; t <= numTasks; t++ {
		tasks <- t
	}
	close(tasks) // Signal that no more tasks will be sent

	// Wait for all workers to finish
	wg.Wait()
	fmt.Println("All tasks completed")
}
