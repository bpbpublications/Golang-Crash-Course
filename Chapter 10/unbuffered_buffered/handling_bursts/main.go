package main

import (
	"fmt"
	"time"
)

func producer(ch chan int) {
	for i := 1; i <= 5; i++ {
		fmt.Printf("Produced: %d\n", i)
		ch <- i
		time.Sleep(500 * time.Millisecond)
	}
	close(ch)
}

func consumer(ch chan int) {
	for data := range ch {
		fmt.Printf("Consumed: %d\n", data)
		time.Sleep(time.Second)
	}
}

func main() {
	ch := make(chan int, 3)

	go producer(ch)
	consumer(ch)
}
