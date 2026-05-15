package main

import (
	"sync"
)

func main() {
	var mu sync.Mutex

	mu.Lock()
	mu.Lock() // Deadlock: Second Lock attempt blocks forever
}
