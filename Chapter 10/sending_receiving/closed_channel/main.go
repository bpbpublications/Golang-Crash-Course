package main

import "fmt"

func main() {
	ch := make(chan int)
	close(ch) // Close the channel

	value, ok := <-ch
	if !ok {
		fmt.Println("Channel is closed")
	} else {
		fmt.Println("Received:", value)
	}
}
