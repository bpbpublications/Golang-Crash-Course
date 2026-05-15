package main

import "fmt"

func main() {
	ch := make(chan string, 3) // Buffered channel with capacity 3

	ch <- "Message 1"
	ch <- "Message 2"
	ch <- "Message 3"

	fmt.Println(<-ch) // Receives "Message 1"
	fmt.Println(<-ch) // Receives "Message 2"
	fmt.Println(<-ch) // Receives "Message 3"
}
