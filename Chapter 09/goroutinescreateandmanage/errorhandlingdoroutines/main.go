package main

import (
	"fmt"
	"time"
)

func worker(id int, errChan chan error) {
	if id%2 == 0 {
		errChan <- fmt.Errorf("Worker %d encountered an error", id)
	} else {
		errChan <- nil
	}
}

func main() {
	errChan := make(chan error, 3)
	for i := 1; i <= 3; i++ {
		go worker(i, errChan)
	}
	time.Sleep(time.Second)
	for i := 1; i <= 3; i++ {
		if err := <-errChan; err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("Worker completed successfully")
		}
	}
}
