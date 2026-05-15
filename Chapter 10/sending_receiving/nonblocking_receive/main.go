package main

import "fmt"

func main() {
	ch := make(chan int)

	select {
	case data := <-ch:
		fmt.Println("Data received:", data)
	default:
		fmt.Println("No data available in the channel")
	}
}
