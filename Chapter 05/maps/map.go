package main

import "fmt"

func main() {
	var students map[string]int
	fmt.Println(students == nil) // Output: true

	studentsV1 := make(map[string]int)
	studentsV1["Alice"] = 85
	fmt.Println(studentsV1) // Output: map[Alice:85]

	scores := map[string]int{
		"Alice": 90,
		"Bob":   80,
	}
	fmt.Println(scores) // Output: map[Alice:90 Bob:80]

	products := make(map[string]float64)
	products["Laptop"] = 999.99
	products["Phone"] = 799.49
	fmt.Println(products) // Output: map[Laptop:999.99 Phone:799.49]

	scoresV1 := map[string]int{"Alice": 90, "Bob": 85}
	fmt.Println(scoresV1["Alice"]) // Output: 90
	fmt.Println(scoresV1["Eve"])   // Output: 0 (default zero value for int)

	scoresV2 := map[string]int{"Alice": 90, "Bob": 85}
	if value, exists := scoresV2["Eve"]; exists {
		fmt.Println("Eve's score:", value)
	} else {
		fmt.Println("Eve not found")
	}

	scoresV3 := map[string]int{"Alice": 90, "Bob": 85}
	scoresV3["Bob"] = 95
	fmt.Println(scoresV3) // Output: map[Alice:90 Bob:95]

	scoresV4 := map[string]int{"Alice": 90, "Bob": 85}
	delete(scoresV4, "Alice")
	fmt.Println(scoresV4) // Output: map[Bob:85]

	scoresV5 := map[string]int{"Alice": 90, "Bob": 85}
	fmt.Println("Number of entries:", len(scoresV5)) // Output: 2

	original := map[string]int{"Alice": 90}
	copy := original
	copy["Bob"] = 85

	fmt.Println("Original:", original) // Output: map[Alice:90 Bob:85]
	fmt.Println("Copy:", copy)         // Output: map[Alice:90 Bob:85]

	inventory := map[string]Product{
		"Laptop": {Name: "Laptop", Price: 999.99},
		"Phone":  {Name: "Phone", Price: 799.49},
	}
	fmt.Println(inventory["Laptop"]) // Output: {Laptop 999.99}

	grid := map[Point]string{
		{X: 1, Y: 2}: "Start",
		{X: 3, Y: 4}: "End",
	}
	fmt.Println(grid) // Output: map[{1 2}:Start {3 4}:End]

	words := []string{"go", "python", "go", "java", "go", "python"}
	fmt.Println(countWords(words)) // Output: map[go:3 python:2 java:1]

	config := map[string]string{
		"host": "localhost",
		"port": "8080",
	}
	fmt.Println("Host:", config["host"])

	scoresV6 := map[string]int{"Alice": 90}
	fmt.Println(scoresV6["Bob"]) // Output: 0

}

type Product struct {
	Name  string
	Price float64
}

type Point struct {
	X, Y int
}

func countWords(words []string) map[string]int {
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}
	return wordCount
}
