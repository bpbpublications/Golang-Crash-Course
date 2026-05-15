package main

import (
	"fmt"
	"time"
)

func worker(id int, ch chan int) {
	for task := range ch {
		fmt.Printf("Worker %d processing task %d\n", id, task)
	}
}

func main() {
	ch := make(chan int, 3)

	go worker(1, ch)
	go worker(2, ch)

	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(ch)

	time.Sleep(1 * time.Second)
}
