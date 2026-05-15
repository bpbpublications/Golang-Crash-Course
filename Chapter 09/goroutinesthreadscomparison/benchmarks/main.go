package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	fmt.Printf("Worker %d started\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d completed\n", id)
}

func main() {
	for i := 0; i < 10000; i++ {
		go worker(i)
	}
	time.Sleep(2 * time.Second) // Allow all goroutines to finish
	fmt.Println("All workers completed")
}
