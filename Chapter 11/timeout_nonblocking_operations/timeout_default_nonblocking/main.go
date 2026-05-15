package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string)

	go func() {
		time.Sleep(6 * time.Second)
		ch <- "Task completed"
	}()

	for {
		select {
		case msg := <-ch:
			fmt.Println("Received:", msg)
			return
		case <-time.After(1 * time.Second):
			fmt.Println("Still waiting...")
		default:
			fmt.Println("Processing other tasks...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}
