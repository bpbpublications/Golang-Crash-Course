package main

import (
	"fmt"
	"sync"
)

type SafeMap struct {
	mu    sync.RWMutex
	items map[string]int
}

func (s *SafeMap) Read(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.items[key]
}

func (s *SafeMap) Write(key string, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = value
}

func main() {
	sm := &SafeMap{items: make(map[string]int)}

	sm.Write("a", 1)
	fmt.Println("Value of 'a':", sm.Read("a"))
}
