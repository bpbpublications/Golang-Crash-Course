package main

import (
	"fmt"
	"time"
)

func networkRequest(ch chan string) {
	time.Sleep(3 * time.Second) // Simulate delay
	ch <- "Response received"
}

func main() {
	ch := make(chan string)

	go networkRequest(ch)

	select {
	case res := <-ch:
		fmt.Println(res)
	case <-time.After(2 * time.Second):
		fmt.Println("Timeout: Request took too long")
	}
}
