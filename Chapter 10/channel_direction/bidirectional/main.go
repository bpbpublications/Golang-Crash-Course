package main

import "fmt"

func main() {
	ch := make(chan string) // Bidirectional channel

	go func() {
		ch <- "Hello, Go!" // Sending data
	}()

	msg := <-ch // Receiving data
	fmt.Println("Message:", msg)
}
