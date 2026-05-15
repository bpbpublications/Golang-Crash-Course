package main

import (
	"fmt"
	"time"
)

type TokenBucket struct {
	tokens        int
	maxTokens     int
	refillRate    int
	refillTicker  *time.Ticker
	requestTicker *time.Ticker
}

func NewTokenBucket(maxTokens, refillRate int, refillInterval time.Duration) *TokenBucket {
	bucket := &TokenBucket{
		maxTokens:    maxTokens,
		refillRate:   refillRate,
		tokens:       maxTokens,
		refillTicker: time.NewTicker(refillInterval),
	}

	go bucket.refill()
	return bucket
}

func (tb *TokenBucket) refill() {
	for range tb.refillTicker.C {
		if tb.tokens < tb.maxTokens {
			tb.tokens += tb.refillRate
			if tb.tokens > tb.maxTokens {
				tb.tokens = tb.maxTokens
			}
		}
	}
}

func (tb *TokenBucket) Allow() bool {
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

func main() {
	bucket := NewTokenBucket(5, 1, 1*time.Second)

	for i := 0; i < 10; i++ {
		if bucket.Allow() {
			fmt.Printf("Request %d allowed\n", i+1)
		} else {
			fmt.Printf("Request %d denied\n", i+1)
		}
		time.Sleep(500 * time.Millisecond)
	}
}
