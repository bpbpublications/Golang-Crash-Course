package main

import "fmt"

func main() {
	fmt.Println(sum(1, 2, 3))       // Output: 6
	fmt.Println(sum(4, 5, 6, 7, 8)) // Output: 30
	fmt.Println(sum())              // Output: 0 (no arguments provided)

	printNames("Alice", "Bob", "Charlie")

	greetAll("Hello", "Alice", "Bob", "Charlie")

	values := []int{1, 2, 3, 4, 5}
	fmt.Println(sumSlice(values...)) // Output: 15

	displayNumbers()          // Output: No numbers provided.
	displayNumbers(5, 10, 15) // Output: 5, 10, 15

	result, err := average(2.0, 4.0, 6.0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Average:", result) // Output: Average: 4
	}

	printDetails("Alice", 25, true)

	fmt.Printf("Name: %s, Age: %d\n", "Alice", 25)

	fmt.Printf("Max no:", max(4, 6, 4, 3, 6, 8, 5))

	logError("File not found", "filename.txt", "attempt 3", 404)

}

func sum(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func printNames(names ...string) {
	for i, name := range names {
		fmt.Printf("Name %d: %s\n", i+1, name)
	}
}

func greetAll(greeting string, names ...string) {
	for _, name := range names {
		fmt.Println(greeting, name)
	}
}

func sumSlice(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func displayNumbers(numbers ...int) {
	if len(numbers) == 0 {
		fmt.Println("No numbers provided.")
		return
	}
	for _, number := range numbers {
		fmt.Println(number)
	}
}

func average(numbers ...float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("no numbers provided")
	}
	total := 0.0
	for _, number := range numbers {
		total += number
	}
	return total / float64(len(numbers)), nil
}

func printDetails(details ...interface{}) {
	for _, detail := range details {
		fmt.Println(detail)
	}
}

func max(numbers ...int) int {
	if len(numbers) == 0 {
		return 0 // or handle as needed
	}
	maxVal := numbers[0]
	for _, num := range numbers {
		if num > maxVal {
			maxVal = num
		}
	}
	return maxVal
}

func logError(message string, details ...interface{}) {
	fmt.Print("Error: ", message)
	for _, detail := range details {
		fmt.Print(" - ", detail)
	}
	fmt.Println()
}
