package main

import "fmt"

func sendData(ch chan<- string) {
	ch <- "Sending to a send-only channel"
}

func main() {
	ch := make(chan string)

	go sendData(ch)   // Pass the channel as send-only
	fmt.Println(<-ch) // Receive data
}
