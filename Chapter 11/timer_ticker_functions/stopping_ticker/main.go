package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)

	go func() {
		time.Sleep(3 * time.Second)
		ticker.Stop()
		fmt.Println("Ticker stopped")
		done <- true // Notify main routine that the ticker has stopped
	}()

	for {
		select {
		case tick := <-ticker.C:
			fmt.Println("Tick at:", tick)
		case <-done:
			fmt.Println("Exiting ticker loop")
			return
		}
	}
}
