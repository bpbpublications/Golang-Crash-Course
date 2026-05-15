package main

import (
	"fmt"
	"time"
)

func main() {
	tasks := make(chan string, 3)
	tasks <- "Task 1"
	tasks <- "Task 2"

	for {
		select {
		case task := <-tasks:
			fmt.Println("Processing:", task)
		default:
			fmt.Println("No tasks available")
			time.Sleep(1 * time.Second)
		}
	}
}
