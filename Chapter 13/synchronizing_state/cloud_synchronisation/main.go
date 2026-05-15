package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false

	go func() {
		cond.L.Lock()
		for !ready {
			cond.Wait()
		}
		fmt.Println("Goroutine proceeding")
		cond.L.Unlock()
	}()

	cond.L.Lock()
	ready = true
	cond.Signal()
	cond.L.Unlock()
}
