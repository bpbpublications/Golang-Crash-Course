package main

import "fmt"

func sendData(ch chan string) {
	ch <- "Hello, Unbuffered Channel!"
	fmt.Println("Data sent")
}

func main() {
	ch := make(chan string)

	go sendData(ch)

	msg := <-ch // Receives data
	fmt.Println("Received:", msg)
}
