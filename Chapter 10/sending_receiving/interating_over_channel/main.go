package main

import "fmt"

func sender(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(ch) // Close the channel to signal no more data
}

func main() {
	ch := make(chan int)
	go sender(ch)

	for data := range ch {
		fmt.Println("Received:", data)
	}

	fmt.Println("Channel closed, no more data")
}
