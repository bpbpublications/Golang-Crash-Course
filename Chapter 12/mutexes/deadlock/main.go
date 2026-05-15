package main

import (
	"sync"
)

func main() {
	var mu sync.Mutex

	mu.Lock()
	mu.Lock() // Deadlock: Attempting to lock an already locked mutex
}
