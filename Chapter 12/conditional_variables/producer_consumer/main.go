package main

import (
	"fmt"
	"sync"
)

type Queue struct {
	items []int
	cond  *sync.Cond
}

func (q *Queue) Enqueue(item int) {
	q.cond.L.Lock()
	q.items = append(q.items, item)
	fmt.Printf("Enqueued: %d\n", item)
	q.cond.Signal() // Notify a waiting consumer
	q.cond.L.Unlock()
}

func (q *Queue) Dequeue() int {
	q.cond.L.Lock()
	for len(q.items) == 0 {
		q.cond.Wait() // Wait for data to be available
	}
	item := q.items[0]
	q.items = q.items[1:]
	fmt.Printf("Dequeued: %d\n", item)
	q.cond.L.Unlock()
	return item
}

func main() {
	queue := &Queue{
		items: []int{},
		cond:  sync.NewCond(&sync.Mutex{}),
	}

	go func() {
		for i := 1; i <= 5; i++ {
			queue.Enqueue(i)
		}
	}()

	for i := 1; i <= 5; i++ {
		queue.Dequeue()
	}
}
