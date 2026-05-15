package main

import "fmt"

func publish(data string, subscribers ...chan string) {
	for _, sub := range subscribers {
		sub <- data
	}
}

func main() {
	sub1 := make(chan string)
	sub2 := make(chan string)

	go func() {
		for msg := range sub1 {
			fmt.Println("Subscriber 1 received:", msg)
		}
	}()

	go func() {
		for msg := range sub2 {
			fmt.Println("Subscriber 2 received:", msg)
		}
	}()

	publish("Hello, Go!", sub1, sub2)

	close(sub1)
	close(sub2)
}
