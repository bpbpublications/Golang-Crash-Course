package main

import (
	"fmt"
	"time"
)

func longTask(shutdown chan struct{}) {
	for i := 1; i <= 10; i++ {
		select {
		case <-shutdown:
			fmt.Println("Task interrupted, cleaning up")
			return
		case <-time.After(1 * time.Second): // Wait 1 second before the next step
			fmt.Printf("Processing step %d\n", i)
		}
	}
	fmt.Println("Task completed successfully")
}

func main() {
	shutdown := make(chan struct{})

	go longTask(shutdown)

	time.Sleep(5 * time.Second) // Simulate work
	fmt.Println("Sending shutdown signal")
	close(shutdown)

	// Allow some time for the cleanup message to print
	time.Sleep(1 * time.Second)
}
