package main

import (
	"fmt"
	"time"
)

var counter int

func increment() {
	for i := 0; i < 1000000; i++ { // Increase iterations to increase overlap
		counter++
		time.Sleep(time.Nanosecond) // Add a small delay to force context switching
	}
}

func main() {
	go increment() // First goroutine
	go increment() // Second goroutine

	time.Sleep(2 * time.Second) // Allow time for both goroutines to finish
	fmt.Println("Final Counter:", counter)
}
