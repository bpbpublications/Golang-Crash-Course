package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
)

func main() {
	// Assigning an anonymous function to a variable
	add := func(x, y int) int {
		return x + y
	}

	// Using the function assigned to the variable
	result := add(10, 5)
	fmt.Println("Addition Result:", result) // Output: Addition Result: 15

	// Another anonymous function assigned to a variable
	greet := func(name string) {
		fmt.Printf("Hello, %s!\n", name)
	}

	// Using the function assigned to the variable
	greet("Venkatesh") // Output: Hello, Venkatesh!

	resultOne := applyOperation(5, 3, func(x, y int) int {
		return x * y
	})
	fmt.Println("Result:", resultOne) // Output: Result: 15

	double := multiplier(2)
	fmt.Println(double(5)) // Output: 10

	increment := counter()
	fmt.Println(increment()) // Output: 1
	fmt.Println(increment()) // Output: 2
	fmt.Println(increment()) // Output: 3

	numbers := []int{5, 2, 6, 3, 1}
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i] < numbers[j]
	})

	fmt.Println(numbers) // Output: [1 2 3 5 6]

	//uncomment this function by placing file name in parameter
	//processFile("C:\\Users\\venka\\Downloads\\test.txt")

	doTask := func(taskName string, callback func()) {
		fmt.Println("Starting:", taskName)
		callback()
		fmt.Println("Finished:", taskName)
	}
	doTask("Task 1", func() {
		fmt.Println("Executing callback...")
	})

	//uncomment this function by placing file name in parameter
	//readFile("C:\\Users\\venka\\Downloads\\test.txt")

	resultFloat, err := divideFloat(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", resultFloat)
	}

	fmt.Println(findItem(12))
	fmt.Println(findItemV1(12))

	fmt.Println(readFileV1("/tmp/test"))

	fmt.Println(processFileV1("/tmp/test"))

	fmt.Println(findResource(1))

	data, err := fetchData(10)
	if err != nil {
		log.Println("Error fetching data:", err)
	}
	fmt.Println(data)

} //end of main

func applyOperation(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

func multiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func processFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		fmt.Println("Closing the file.")
		file.Close()
	}()
	fmt.Println("Processing the file:", filename)
}

func readFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close() // Ensure the file is closed when readFile completes

	// Perform file operations
}

func divideFloat(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

func findItem(id int) (string, error) {
	var errNotFound = errors.New("item not found")

	if id != 123 {
		return "", errNotFound
	}
	return "Item123", nil
}

func findItemV1(id int) (string, error) {
	if id != 123 {
		return "", fmt.Errorf("item with id %d not found", id)
	}
	return "Item123", nil
}

func readFileV1(filename string) error {
	err := fmt.Errorf("file not found")
	return fmt.Errorf("failed to open file %s: %w", filename, err)
}

func processFileV1(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	// Process the file
	return nil
}

var ErrNotFound = errors.New("not found")

func findResource(id int) error {
	return ErrNotFound
}

type Data struct {
	ID   int
	Name string
}

func fetchData(id int) (Data, error) {
	data, err := fetchFromDatabase(id)
	if err != nil {
		return Data{}, fmt.Errorf("fetchData failed: %w", err) // Return zero value for Data
	}
	return data, nil
}

// Mock function to simulate fetching from a database
func fetchFromDatabase(id int) (Data, error) {
	// Simulate an error for demonstration
	if id <= 0 {
		return Data{}, fmt.Errorf("invalid ID")
	}
	// Simulate successful fetch
	return Data{ID: id, Name: "Sample Data"}, nil
}
