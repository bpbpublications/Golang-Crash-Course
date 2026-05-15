package main

import (
	"fmt"
	"time"
)

func worker(id int, ch chan int) {
	fmt.Printf("Worker %d waiting for task\n", id)
	task := <-ch // Waits for a task to be sent
	fmt.Printf("Worker %d processing task %d\n", id, task)
}

func main() {
	ch := make(chan int)

	for i := 1; i <= 3; i++ {
		go worker(i, ch)
	}

	for task := 1; task <= 3; task++ {
		fmt.Printf("Sending task %d\n", task)
		ch <- task // Sends tasks to workers
		time.Sleep(time.Second)
	}
}
