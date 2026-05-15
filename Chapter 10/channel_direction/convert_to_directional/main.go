package main

import "fmt"

func sender(ch chan<- int) {
	ch <- 42 // Send data
}

func receiver(ch <-chan int) {
	fmt.Println("Received:", <-ch) // Receive data
}

func main() {
	ch := make(chan int)

	go sender(ch)   // Pass as send-only
	go receiver(ch) // Pass as receive-only
}
