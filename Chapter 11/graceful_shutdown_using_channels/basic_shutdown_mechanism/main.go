package main

import (
	"fmt"
	"time"
)

func worker(shutdown chan bool) {
	for {
		select {
		case <-shutdown:
			fmt.Println("Worker shutting down")
			return
		default:
			fmt.Println("Worker is running...")
			time.Sleep(1 * time.Second)
		}
	}
}

func main() {
	shutdown := make(chan bool)

	go worker(shutdown)

	time.Sleep(5 * time.Second) // Simulate work
	fmt.Println("Sending shutdown signal")
	shutdown <- true // Signal the worker to stop
}
