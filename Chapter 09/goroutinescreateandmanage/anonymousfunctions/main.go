package main

import (
	"fmt"
	"time"
)

func main() {
	go func(message string) {
		fmt.Println(message)
	}("Hello, Go!")
	time.Sleep(time.Second)
}
