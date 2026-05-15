package main

import (
	"fmt"
)

func stateManager(ch chan int, done chan bool) {
	counter := 0
	for {
		select {
		case val := <-ch:
			counter += val
		case <-done:
			fmt.Println("Final Counter:", counter)
			return
		}
	}
}

func main() {
	ch := make(chan int)
	done := make(chan bool)

	go stateManager(ch, done)

	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(done)
}
