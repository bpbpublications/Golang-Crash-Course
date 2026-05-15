package main

import (
	"fmt"
	"sync"
)

func worker(id int, ch chan int, wg *sync.WaitGroup) {
	defer wg.Done() // Decrement counter when done
	for task := range ch {
		fmt.Printf("Worker %d processing task %d\n", id, task)
	}
}

func main() {
	var wg sync.WaitGroup
	ch := make(chan int)

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, ch, &wg)
	}

	for task := 1; task <= 5; task++ {
		ch <- task
	}
	close(ch) // Close channel to signal no more tasks

	wg.Wait() // Wait for all workers to complete
	fmt.Println("All workers completed")
}
