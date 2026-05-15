package main

import "fmt"

func main() {
	var i interface{} = "Hello, Go!"

	// Attempting a type assertion
	str, ok := i.(string)
	if ok {
		fmt.Println("String value:", str) // Output: String value: Hello, Go!
	} else {
		fmt.Println("Type assertion failed")
	}

	// Invalid assertion
	num, ok := i.(int)
	if !ok {
		fmt.Println("Type assertion failed for int") // Output: Type assertion failed for int
	}
	fmt.Println(num)

	var iV1 interface{} = 42

	// Correct assertion
	fmt.Println(iV1.(int)) // Output: 42

	// Incorrect assertion (causes a panic)
	//fmt.Println(iV1.(string)) // Panic: interface conversion: interface {} is int, not string

	var iV2 interface{} = 3.14

	switch v := iV2.(type) {
	case int:
		fmt.Println("Integer:", v)
	case float64:
		fmt.Println("Float:", v) // Output: Float: 3.14
	case string:
		fmt.Println("String:", v)
	default:
		fmt.Println("Unknown type")
	}

	var iV3 interface{} = "GoLang"

	switch v := iV3.(type) {
	case int, float64:
		fmt.Println("Numeric type:", v)
	case string:
		fmt.Println("String type:", v) // Output: String type: GoLang
	default:
		fmt.Println("Unhandled type")
	}

}

func LogValue(v interface{}) {
	switch v := v.(type) {
	case int:
		fmt.Println("Integer:", v)
	case float64:
		fmt.Println("Float:", v)
	case string:
		fmt.Println("String:", v)
	default:
		fmt.Println("Unknown type")
	}
}

type NotFoundError struct {
	Resource string
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("Resource %s not found", e.Resource)
}

func HandleError(err error) {
	switch e := err.(type) {
	case NotFoundError:
		fmt.Println("Not Found:", e.Resource)
	default:
		fmt.Println("General error:", err)
	}
}
