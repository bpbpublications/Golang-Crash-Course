package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Task scheduled...")
	time.AfterFunc(2*time.Second, func() {
		fmt.Println("Task executed after 2 seconds")
	})

	time.Sleep(3 * time.Second) // Wait to observe the timer execution
}
