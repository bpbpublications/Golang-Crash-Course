package main

import (
	"fmt"
	"sync"
)

func worker(id int, tasks <-chan int, errors chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		if task%2 == 0 {
			errors <- fmt.Errorf("worker %d: error processing task %d", id, task)
		} else {
			fmt.Printf("worker %d processed task %d\n", id, task)
		}
	}
}

func main() {
	tasks := make(chan int, 5)
	errors := make(chan error, 5)
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, tasks, errors, &wg)
	}

	for i := 1; i <= 10; i++ {
		tasks <- i
	}
	close(tasks)

	go func() {
		wg.Wait()
		close(errors)
	}()

	for err := range errors {
		fmt.Println("Error:", err)
	}
}
