package main

import (
	"fmt"
	"time"
)

func throttle(requests []int, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for _, req := range requests {
		<-ticker.C
		fmt.Printf("Processing request: %d\n", req)
	}
}

func main() {
	requests := []int{1, 2, 3, 4, 5}
	throttle(requests, 500*time.Millisecond)
}
