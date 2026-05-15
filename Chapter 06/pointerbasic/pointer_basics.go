package main

import "fmt"

func main() {
	x := 42
	fmt.Println("Value of x:", x)    // Output: 42
	fmt.Println("Address of x:", &x) // Output: Memory address of x (e.g., 0xc0000100e0)

	var ptr *int = &x // ptr now stores the address of x
	fmt.Println("Value of ptr:", ptr)

	xV1 := 10
	ptrV1 := &xV1
	fmt.Println(*ptrV1) // Output: 10 (value at the address)
	*ptrV1 = 20
	fmt.Println(xV1) // Output: 20 (value of x updated via pointer)

	var ptrV2 *int
	fmt.Println(ptrV2 == nil) // Output: true

	var ptrV3 *int
	if ptrV3 != nil {
		fmt.Println(*ptrV3) // Safe dereferencing
	} else {
		fmt.Println("Pointer is nil")
	}

	xV2 := 10
	modifyValue(xV2)
	fmt.Println("After modifyValue:", xV2) // Output: 10 (unchanged)

	modifyPointer(&xV2)
	fmt.Println("After modifyPointer:", xV2) // Output: 20 (changed via pointer)

	person := Person{Name: "Alice", Age: 25}
	updateAge(&person, 30)
	fmt.Println(person.Age) // Output: 30

}

func modifyValue(val int) {
	val = 20
}

func modifyPointer(ptr *int) {
	*ptr = 20
}

type Person struct {
	Name string
	Age  int
}

func updateAge(p *Person, newAge int) {
	p.Age = newAge
}
