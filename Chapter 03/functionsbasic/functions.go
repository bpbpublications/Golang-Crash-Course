package main

import "fmt"

func main() {
	greet()
	displayMessage("hello world")
	println(calculateSquare(5))

	var sayHello = greet
	sayHello() // Output: Hello!

	greetUser("Alice", 25)

	sum := add(3, 5, 7)
	fmt.Println("Sum:", sum) // Output: Sum: 15

	result := square(5)
	fmt.Println("Square:", result) // Output: Square: 25

	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result) // Output: Result: 5
	}

	area, perimeter := rectangleProperties(5, 10)
	fmt.Println("Area:", area, "Perimeter:", perimeter) // Output: Area: 50 Perimeter: 30

	sumCalculated, _ := performCalculation(3, 4)
	fmt.Println("Sum:", sumCalculated) // Output: Sum: 7

	x := 10
	modifyValue(x)
	fmt.Println("Outside function:", x) // Output: Outside function: 10

	xPointer := 10
	modifyValuePointer(&xPointer)
	fmt.Println("Modified value:", x) // Output: Modified value: 20

	double := multiplier(2)
	fmt.Println(double(5)) // Output: 10

}

func greet() {
	fmt.Println("Hello, welcome to Go!")
}

func displayMessage(message string) {
	fmt.Println("Message:", message)
}

func calculateSquare(num int) int {
	square := num * num
	return square
}

func greetUser(name string, age int) {
	fmt.Printf("Hello, %s! You are %d years old.\n", name, age)
}

func add(x, y, z int) int {
	return x + y + z
}

func square(number int) int {
	return number * number
}

func divide(dividend, divisor int) (int, error) {
	if divisor == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return dividend / divisor, nil
}

func rectangleProperties(length, width int) (area, perimeter int) {
	area = length * width
	perimeter = 2 * (length + width)
	return // Automatically returns area and perimeter
}

func performCalculation(x, y int) (int, int) {
	sum := x + y
	product := x * y
	return sum, product
}

func modifyValue(x int) {
	x = x + 10
	fmt.Println("Inside function:", x) // Output: Inside function: 20
}

func modifyValuePointer(x *int) {
	*x = *x + 10
}

func multiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}
