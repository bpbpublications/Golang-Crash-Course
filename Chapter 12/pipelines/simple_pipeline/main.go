package main

import (
	"fmt"
)

func source(data []int, out chan int) {
	for _, v := range data {
		out <- v
	}
	close(out)
}

func square(in, out chan int) {
	for v := range in {
		out <- v * v
	}
	close(out)
}

func sink(in chan int) {
	for result := range in {
		fmt.Println("Result:", result)
	}
}

func main() {
	data := []int{1, 2, 3, 4, 5}

	ch1 := make(chan int)
	ch2 := make(chan int)

	go source(data, ch1)
	go square(ch1, ch2)
	sink(ch2)
}
