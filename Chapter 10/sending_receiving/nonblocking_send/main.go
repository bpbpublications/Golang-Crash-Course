package main

import "fmt"

func main() {
	ch := make(chan int)

	select {
	case ch <- 42:
		fmt.Println("Data sent successfully")
	default:
		fmt.Println("Channel is not ready for sending")
	}
}
