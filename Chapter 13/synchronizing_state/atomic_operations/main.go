package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var counter int64

	for i := 0; i < 10; i++ {
		go atomic.AddInt64(&counter, 1)
	}

	atomic.StoreInt64(&counter, atomic.LoadInt64(&counter)+1)
	fmt.Println("Final Counter:", atomic.LoadInt64(&counter))
}
