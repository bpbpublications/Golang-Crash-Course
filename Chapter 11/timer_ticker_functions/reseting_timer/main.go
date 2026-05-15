package main

import (
	"fmt"
	"time"
)

func main() {
	timer := time.NewTimer(3 * time.Second)
	fmt.Println("Timer set for 3 seconds")

	timer.Reset(1 * time.Second)
	fmt.Println("Timer reset to 1 second")

	<-timer.C
	fmt.Println("Timer expired")
}
