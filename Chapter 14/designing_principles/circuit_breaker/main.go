package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
)

func main() {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		MaxRequests: 5,
		Timeout:     10 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// Trip the breaker if more than 3 failures occur
			return counts.ConsecutiveFailures > 3
		},
	})

	for i := 0; i < 10; i++ {
		_, err := cb.Execute(func() (interface{}, error) {
			resp, err := http.Get("http://example.com")
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			return resp.Status, nil
		})

		if err != nil {
			fmt.Println("Request failed:", err)
		} else {
			fmt.Println("Request succeeded")
		}

		time.Sleep(1 * time.Second) // Avoid overwhelming the server
	}
}
