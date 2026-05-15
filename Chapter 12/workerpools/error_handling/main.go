package main

import (
	"fmt"
	"sync"
)

func worker(id int, tasks <-chan int, errors chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		if task%3 == 0 {
			errors <- fmt.Errorf("Worker %d failed on task %d", id, task)
		} else {
			fmt.Printf("Worker %d completed task %d\n", id, task)
		}
	}
}

func main() {
	const numWorkers = 3
	const numTasks = 10

	tasks := make(chan int, numTasks)
	errors := make(chan error, numTasks)
	var wg sync.WaitGroup

	// Start workers
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, tasks, errors, &wg)
	}

	// Send tasks to workers
	for t := 1; t <= numTasks; t++ {
		tasks <- t
	}
	close(tasks)

	// Close the errors channel once all workers are done
	go func() {
		wg.Wait()
		close(errors)
	}()

	// Process errors
	for err := range errors {
		fmt.Println("Error:", err)
	}
}
