package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu1, mu2 sync.Mutex

	go func() {
		mu1.Lock()
		mu2.Lock()
		fmt.Println("Goroutine 1")
		mu2.Unlock()
		mu1.Unlock()
	}()

	go func() {
		mu1.Lock()
		mu2.Lock()
		fmt.Println("Goroutine 2")
		mu2.Unlock()
		mu1.Unlock()
	}()
}
