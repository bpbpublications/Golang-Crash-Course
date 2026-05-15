package main

import (
	"fmt"
	"sync"
)

func safeIncrement(mu *sync.Mutex, counter *int) {
	mu.Lock()
	defer mu.Unlock()

	*counter++
	fmt.Println("Counter:", *counter)
}

func main() {
	var mu sync.Mutex
	counter := 0

	safeIncrement(&mu, &counter)
}
