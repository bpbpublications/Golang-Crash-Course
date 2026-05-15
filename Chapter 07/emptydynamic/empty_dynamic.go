package main

import "fmt"

func main() {
	var data interface{}

	data = 42
	fmt.Println(data) // Output: 42

	data = "Hello, Go!"
	fmt.Println(data) // Output: Hello, Go!

	data = []int{1, 2, 3}
	fmt.Println(data) // Output: [1 2 3]

	PrintValue(42)             // Output: Value: 42
	PrintValue("Dynamic!")     // Output: Value: Dynamic!
	PrintValue([]int{1, 2, 3}) // Output: Value: [1 2 3]

	result := DynamicResult()
	fmt.Println(result) // Output: This could be anything!

	var i interface{} = "Hello"

	str, ok := i.(string)
	if ok {
		fmt.Println("String:", str)
	}

	Process(42)
	Process("Dynamic")
	Process([]int{1, 2, 3})

}

func PrintValue(value interface{}) {
	fmt.Println("Value:", value)
}

func DynamicResult() interface{} {
	return "This could be anything!"
}

func Process(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	case []int:
		fmt.Println("Slice of int:", v)
	default:
		fmt.Println("Unknown type")
	}
}
