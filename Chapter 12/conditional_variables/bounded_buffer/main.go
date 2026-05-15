package main

import (
	"fmt"
	"sync"
)

type BoundedBuffer struct {
	items   []int
	maxSize int
	cond    *sync.Cond
}

func NewBoundedBuffer(size int) *BoundedBuffer {
	return &BoundedBuffer{
		items:   make([]int, 0, size),
		maxSize: size,
		cond:    sync.NewCond(&sync.Mutex{}),
	}
}

func (b *BoundedBuffer) Produce(item int) {
	b.cond.L.Lock()
	for len(b.items) == b.maxSize {
		b.cond.Wait() // Wait for space
	}
	b.items = append(b.items, item)
	fmt.Printf("Produced: %d\n", item)
	b.cond.Broadcast() // Notify all consumers
	b.cond.L.Unlock()
}

func (b *BoundedBuffer) Consume() int {
	b.cond.L.Lock()
	for len(b.items) == 0 {
		b.cond.Wait() // Wait for data
	}
	item := b.items[0]
	b.items = b.items[1:]
	fmt.Printf("Consumed: %d\n", item)
	b.cond.Broadcast() // Notify all producers
	b.cond.L.Unlock()
	return item
}

func main() {
	buffer := NewBoundedBuffer(3)

	var wg sync.WaitGroup

	// Producer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			buffer.Produce(i)
		}
	}()

	// Consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			buffer.Consume()
		}
	}()

	wg.Wait()
}
