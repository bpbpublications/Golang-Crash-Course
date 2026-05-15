package main

import "fmt"

func receiver(ch chan string) {
	data := <-ch // Receive data from the channel
	fmt.Println("Data received:", data)
}

func main() {
	ch := make(chan string)
	go receiver(ch)

	ch <- "Hello, Go!" // Send data to the channel
	fmt.Println("Data sent to the channel")
}
