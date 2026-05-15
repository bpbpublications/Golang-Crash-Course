package main

import (
	"fmt"
	"time"
)

func worker(ch chan int) {
	for task := range ch {
		fmt.Printf("Processing task %d\n", task)
		time.Sleep(time.Second) // Simulate work
	}
	fmt.Println("Worker completed")
}

func main() {
	ch := make(chan int, 2) // Buffered channel with capacity 2

	go worker(ch)

	for task := 1; task <= 5; task++ {
		fmt.Printf("Sending task %d\n", task)
		ch <- task
	}

	close(ch) // Close the channel to signal no more tasks
}
