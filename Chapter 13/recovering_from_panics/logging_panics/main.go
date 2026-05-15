package main

import (
	"fmt"
	"runtime"
)

func recoverAndLog() {
	if r := recover(); r != nil {
		buf := make([]byte, 1024)
		runtime.Stack(buf, false)
		fmt.Printf("Recovered from panic: %v\nStack trace:\n%s\n", r, buf)
	}
}

func worker() {
	defer recoverAndLog()
	panic("Worker panicked")
}

func main() {
	go worker()
	fmt.Println("Main function continues")
}
