package main

import "fmt"

func main() {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	select {
	case ch1 <- 42: // Send data to ch1
		fmt.Println("Sent data to ch1")
	case ch2 <- 84: // Send data to ch2
		fmt.Println("Sent data to ch2")
	case data := <-ch1: // Receive data from ch1
		fmt.Println("Received from ch1:", data)
	case data := <-ch2: // Receive data from ch2
		fmt.Println("Received from ch2:", data)
	default:
		fmt.Println("No channel ready")
	}
}
