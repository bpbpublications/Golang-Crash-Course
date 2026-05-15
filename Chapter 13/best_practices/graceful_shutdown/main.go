package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup, ch <-chan int) {
	defer wg.Done()
	for task := range ch {
		if task < 0 {
			fmt.Printf("worker %d encountered error: negative task %d\n", id, task)
			return
		}
		fmt.Printf("worker %d processed task %d\n", id, task)
	}
}

func main() {
	var wg sync.WaitGroup
	tasks := make(chan int, 5)

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg, tasks)
	}

	for i := -1; i < 5; i++ {
		tasks <- i
	}
	close(tasks)

	wg.Wait()
	fmt.Println("All workers completed")
}
