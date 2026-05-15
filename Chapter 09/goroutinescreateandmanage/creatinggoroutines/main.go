package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hello from goroutine!")
}

func main() {
	go sayHello()           // Start a goroutine
	time.Sleep(time.Second) // Allow goroutine to complete
	fmt.Println("Main function completed")
}
