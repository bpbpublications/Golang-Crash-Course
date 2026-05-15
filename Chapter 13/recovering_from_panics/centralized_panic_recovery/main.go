package main

import "fmt"

func safeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered from panic:", r)
			}
		}()
		fn()
	}()
}

func main() {
	safeGo(func() {
		fmt.Println("Goroutine 1 started")
		panic("unexpected error in Goroutine 1")
	})

	safeGo(func() {
		fmt.Println("Goroutine 2 started")
		// No panic
	})

	fmt.Println("Main function continues")
}
