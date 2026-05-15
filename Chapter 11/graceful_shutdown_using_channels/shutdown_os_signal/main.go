package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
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
	shutdown := make(chan struct{})

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go worker(i, shutdown, &wg)
	}

	// Handle OS signals
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	<-sig // Wait for termination signal
	fmt.Println("Received shutdown signal")
	close(shutdown) // Broadcast shutdown to workers

	wg.Wait()
	fmt.Println("All workers have stopped")
}
