package main

import "fmt"

func main() {
	ch := make(chan int)

	// This will block until a receiver is ready
	go func() {
		fmt.Println("Sending data...")
		ch <- 100
		fmt.Println("Data sent")
	}()

	fmt.Println("Receiving data...")
	data := <-ch // Blocks until data is received
	fmt.Println("Data received:", data)
}
