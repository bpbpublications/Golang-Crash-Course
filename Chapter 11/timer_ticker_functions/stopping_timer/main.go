package main

import (
	"fmt"
	"time"
)

func main() {
	timer := time.NewTimer(5 * time.Second)
	done := make(chan bool)

	go func() {
		time.Sleep(2 * time.Second)
		if timer.Stop() {
			fmt.Println("Timer stopped")
		}
		done <- true // Signal that the timer has been stopped
	}()

	select {
	case <-timer.C:
		fmt.Println("Timer expired")
	case <-done:
		fmt.Println("Timer was stopped before expiring")
	}
}
