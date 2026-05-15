package main

import (
	"fmt"
	"time"
)

func producer(ch chan string, msg string) {
	for {
		ch <- msg
		time.Sleep(time.Second)
	}
}

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go producer(ch1, "Message from ch1")
	go producer(ch2, "Message from ch2")

	for i := 0; i < 5; i++ {
		select {
		case msg := <-ch1:
			fmt.Println(msg)
		case msg := <-ch2:
			fmt.Println(msg)
		case <-time.After(2 * time.Second):
			fmt.Println("Timeout!")
		}
	}
}
