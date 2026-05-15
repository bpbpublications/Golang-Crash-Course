package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	value int
	mu    sync.RWMutex
)

func readValue(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	mu.RLock() // Acquire read lock
	fmt.Printf("Goroutine %d reads value: %d\n", id, value)
	time.Sleep(1 * time.Second)
	mu.RUnlock()
}

func writeValue(newValue int, wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock() // Acquire write lock
	fmt.Printf("Writing value: %d\n", newValue)
	value = newValue
	time.Sleep(1 * time.Second)
	mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	value = 42

	wg.Add(3)
	go readValue(1, &wg)
	go readValue(2, &wg)
	go writeValue(100, &wg)

	wg.Wait()
}
