package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	ch <- 42

	select {
	case data := <-ch:
		fmt.Println("Received:", data)
	default:
		fmt.Println("No data available")
	}
}
