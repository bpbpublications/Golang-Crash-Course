package main

import "fmt"

func sender(ch chan int) {
	ch <- 42 // Send data into the channel
	fmt.Println("Data sent to the channel")
}

func main() {
	ch := make(chan int)
	go sender(ch)

	data := <-ch // Receive the data
	fmt.Println("Data received:", data)
}
