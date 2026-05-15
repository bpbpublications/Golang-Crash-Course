package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Waiting for 2 seconds...")
	<-time.After(2 * time.Second)
	fmt.Println("2 seconds passed")
}
