package main

import (
	"fmt"
	"sync"
	"time"
)

type FixedWindowLimiter struct {
	maxRequests int
	count       int
	window      time.Duration
	mu          sync.Mutex
	resetTimer  *time.Timer
}

func NewFixedWindowLimiter(maxRequests int, window time.Duration) *FixedWindowLimiter {
	limiter := &FixedWindowLimiter{
		maxRequests: maxRequests,
		window:      window,
		resetTimer:  time.NewTimer(window),
	}
	go limiter.reset()
	return limiter
}

func (l *FixedWindowLimiter) reset() {
	for {
		<-l.resetTimer.C
		l.mu.Lock()
		l.count = 0
		l.mu.Unlock()
		l.resetTimer.Reset(l.window)
	}
}

func (l *FixedWindowLimiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.count < l.maxRequests {
		l.count++
		return true
	}
	return false
}

func main() {
	limiter := NewFixedWindowLimiter(3, 2*time.Second)

	for i := 0; i < 10; i++ {
		if limiter.Allow() {
			fmt.Printf("Request %d allowed\n", i+1)
		} else {
			fmt.Printf("Request %d denied\n", i+1)
		}
		time.Sleep(500 * time.Millisecond)
	}
}
