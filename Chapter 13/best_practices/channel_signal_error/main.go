package main

import (
	"fmt"
	"time"
)

func worker(id int, ch chan int, errCh chan error) {
	for task := range ch {
		if task%2 == 0 {
			errCh <- fmt.Errorf("worker %d failed on task %d", id, task)
		} else {
			fmt.Printf("worker %d completed task %d\n", id, task)
		}
	}
}

func main() {
	tasks := make(chan int, 5)
	errors := make(chan error)

	go worker(1, tasks, errors)
	go worker(2, tasks, errors)

	go func() {
		for i := 1; i <= 10; i++ {
			tasks <- i
		}
		close(tasks)
	}()

	go func() {
		for err := range errors {
			fmt.Println("Error:", err)
		}
	}()

	time.Sleep(2 * time.Second)
}
