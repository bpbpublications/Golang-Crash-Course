package main

import (
	"fmt"
	"time"
)

func printMessage(msg string) {
	fmt.Println(msg)
}

func main() {
	messages := []string{"Hello", "Concurrency", "Goroutines"}
	for _, msg := range messages {
		go printMessage(msg)
	}
	time.Sleep(time.Second)
}
