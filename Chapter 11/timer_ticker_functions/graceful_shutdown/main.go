package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan bool)
	go func() {
		time.Sleep(3 * time.Second)
		done <- true
	}()

	select {
	case <-done:
		fmt.Println("Task completed within time")
	case <-time.After(2 * time.Second):
		fmt.Println("Timeout: Task took too long")
	}
}
