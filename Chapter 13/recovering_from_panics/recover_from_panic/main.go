package main

import "fmt"

func safeFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("Executing safeFunction")
	panic("something went wrong")
}

func main() {
	fmt.Println("Starting main")
	safeFunction()
	fmt.Println("Continuing execution in main")
}
