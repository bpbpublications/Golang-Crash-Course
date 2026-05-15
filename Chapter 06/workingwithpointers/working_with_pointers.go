package main

import "fmt"

func main() {
	x := 10
	increment(&x)
	fmt.Println("Incremented value:", x) // Output: 11

	ptr := newCounter(5)
	fmt.Println("Counter value:", *ptr) // Output: 5

	person := Person{Name: "Alice", Age: 30}
	updateName(&person, "Bob")
	fmt.Println("Updated Name:", person.Name) // Output: Bob

	personV1 := &Person{Name: "Alice", Age: 25}
	fmt.Println("Name:", personV1.Name) // Access fields directly through the pointer

	rect := &Rectangle{Width: 10, Height: 20}
	rect.Width = 30                           // No need for explicit dereferencing (*rect).Width
	fmt.Println("Updated Width:", rect.Width) // Output:

	numbers := []int{1, 2, 3}
	doubleValues(numbers)
	fmt.Println(numbers) // Output: [2 4 6]

	nums := [3]int{1, 2, 3}
	modifyArray(&nums)
	fmt.Println(nums) // Output: [2 4 6]

	xV1 := 10
	ptrV1 := &xV1
	ptrPtr := &ptrV1
	setTo100(ptrPtr)
	fmt.Println("Updated value of x:", xV1) // Output: 100

	ptrV2 := new(int)   // Allocates memory for an int and returns a pointer
	fmt.Println(*ptrV2) // Output: 0 (zero value of int)
	*ptrV2 = 42
	fmt.Println(*ptrV2) // Output: 42

	slice := make([]int, 5) // Initializes a slice
	fmt.Println(slice)      // Output: [0 0 0 0 0]

	ptrV3 := new([]int) // Creates a pointer to a slice
	fmt.Println(ptrV3)  // Output: &[]

	x, y := 5, 10
	swap(&x, &y)
	fmt.Println("x:", x, "y:", y) // Output: x: 10 y: 5

	ptrV4 := createPointer(42)
	fmt.Println("Value at pointer:", *ptrV4) // Output: 42

	if ptr != nil {
		fmt.Println(*ptr)
	} else {
		fmt.Println("Pointer is nil")
	}

}

func increment(num *int) {
	*num += 1 // Increment the value at the pointer
}

func newCounter(initial int) *int {
	counter := initial
	return &counter
}

type Person struct {
	Name string
	Age  int
}

func updateName(p *Person, newName string) {
	p.Name = newName
}

type Rectangle struct {
	Width, Height float64
}

func doubleValues(slice []int) {
	for i := range slice {
		slice[i] *= 2
	}
}

func modifyArray(arr *[3]int) {
	for i := range arr {
		arr[i] *= 2
	}
}

func setTo100(ptr **int) {
	**ptr = 100
}

func swap(a, b *int) {
	*a, *b = *b, *a
}

func createPointer(value int) *int {
	return &value
}
