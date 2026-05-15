package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		for {
			ch1 <- "Ping from Channel 1"
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		for {
			ch2 <- "Ping from Channel 2"
			time.Sleep(2 * time.Second)
		}
	}()

	for {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}
}
