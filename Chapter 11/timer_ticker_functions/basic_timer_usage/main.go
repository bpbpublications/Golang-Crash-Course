package main

import (
	"fmt"
	"time"
)

func main() {
	timer := time.NewTimer(3 * time.Second)
	fmt.Println("Timer started...")

	<-timer.C // Blocks until the timer fires
	fmt.Println("Timer expired")
}
