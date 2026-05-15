package main

import (
	"fmt"
	"sync"
	"time"
)

func source(data []int, out chan int) {
	for _, v := range data {
		out <- v
		time.Sleep(100 * time.Millisecond) // Simulate delay
	}
	close(out)
}

func double(in, out chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for v := range in {
		out <- v * 2
	}
}

func square(in, out chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for v := range in {
		out <- v * v
	}
}

func sink(in chan int) {
	for result := range in {
		fmt.Println("Processed result:", result)
	}
}

func main() {
	data := []int{1, 2, 3, 4, 5}
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	var wg sync.WaitGroup

	// Start source
	go source(data, ch1)

	// Start processing stages
	wg.Add(2)
	go double(ch1, ch2, &wg)
	go square(ch2, ch3, &wg)

	// Start sink in a separate goroutine
	go sink(ch3)

	wg.Wait()
	close(ch3) // Ensure the final channel is closed
}
