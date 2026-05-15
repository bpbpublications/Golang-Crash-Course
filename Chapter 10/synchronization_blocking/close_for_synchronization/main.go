package main

import "fmt"

func main() {
	ch := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
		}
		close(ch) // Close the channel
	}()

	for data := range ch { // Receive until the channel is closed
		fmt.Println("Received:", data)
	}

	fmt.Println("All data received")
}
