package main

import (
	mu "code/chapter8/creatingpackages/mathutils"
	"fmt"
)

func main() {
	sum := mu.Add(3, 5)
	fmt.Println("Sum:", sum) // Output: Sum: 8
}

func init() {
	fmt.Println("Initializing configuration...")
}
