package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var counter int64

	go func() {
		atomic.AddInt64(&counter, 1)
	}()
	atomic.AddInt64(&counter, 1)

	fmt.Println("Final Counter:", atomic.LoadInt64(&counter))
}
