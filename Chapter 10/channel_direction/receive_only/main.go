package main

import "fmt"

func receiveData(ch <-chan string) {
	fmt.Println("Received:", <-ch)
}

func main() {
	ch := make(chan string)

	go func() {
		ch <- "Hello from send goroutine"
	}()

	receiveData(ch) // Pass the channel as receive-only
}
