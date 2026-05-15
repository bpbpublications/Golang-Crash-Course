package main

import (
	"fmt"
	"time"
)

func sender(id int, ch chan<- string) {
	for i := 0; i < 3; i++ {
		ch <- fmt.Sprintf("Message %d from Sender %d", i, id)
		time.Sleep(time.Second)
	}
}

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go sender(1, ch1)
	go sender(2, ch2)

	for i := 0; i < 6; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received:", msg2)
		}
	}
}
