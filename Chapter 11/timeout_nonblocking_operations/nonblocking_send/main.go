package main

import "fmt"

func main() {
	ch := make(chan int)

	select {
	case ch <- 42:
		fmt.Println("Data sent")
	default:
		fmt.Println("Channel not ready for sending")
	}
}
