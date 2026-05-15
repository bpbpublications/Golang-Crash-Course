package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Worker %d recovered from panic: %v\n", id, r)
		}
	}()

	fmt.Printf("Worker %d starting\n", id)
	if id == 2 {
		panic(fmt.Sprintf("Worker %d encountered an error", id))
	}
	fmt.Printf("Worker %d completed\n", id)
}

func main() {
	for i := 1; i <= 3; i++ {
		go worker(i)
	}

	time.Sleep(1 * time.Second) // Allow goroutines to complete
	fmt.Println("Main function continues execution")
}
