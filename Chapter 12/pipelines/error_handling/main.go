package main

import (
	"fmt"
)

func process(in, out chan int, errChan chan error) {
	for v := range in {
		if v < 0 {
			errChan <- fmt.Errorf("negative value: %d", v)
			continue
		}
		out <- v * 2
	}
	close(out)
}

func main() {
	input := make(chan int)
	output := make(chan int)
	errors := make(chan error)

	go func() {
		input <- 1
		input <- -1 // Simulate error
		input <- 3
		close(input)
	}()

	go process(input, output, errors)

	for {
		select {
		case res, ok := <-output:
			if !ok {
				return
			}
			fmt.Println("Result:", res)
		case err := <-errors:
			fmt.Println("Error:", err)
		}
	}
}
