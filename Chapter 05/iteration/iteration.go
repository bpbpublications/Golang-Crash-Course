package main

import "fmt"

func main() {
	fruits := []string{"Apple", "Banana", "Cherry"}
	for index, value := range fruits {
		fmt.Printf("Index: %d, Value: %s\n", index, value)
	}

	for _, value := range fruits {
		fmt.Println("Value:", value)
	}

	//If you only need the index:
	for index := range fruits {
		fmt.Println("Index:", index)
	}

	numbers := []int{1, 2, 3}
	for index := range numbers {
		numbers[index] *= 2 // Double each element
	}
	fmt.Println(numbers) // Output: [2 4 6]

	numbersV1 := []int{10, 20, 30, 40}
	for index, value := range numbersV1 {
		if value == 30 {
			fmt.Println("Found at index:", index)
			break
		}
	}

	numbersV2 := []int{1, 2, 3, 4, 5}
	for _, value := range numbersV2 {
		if value%2 == 0 {
			continue // Skip even numbers
		}
		fmt.Println("Odd number:", value)
	}

	scores := map[string]int{"Alice": 90, "Bob": 85, "Charlie": 95}
	for key, value := range scores {
		fmt.Printf("Key: %s, Value: %d\n", key, value)
	}

	cities := map[string]string{"India": "Delhi", "USA": "Washington", "Japan": "Tokyo"}
	for key, value := range cities {
		fmt.Printf("Country: %s, Capital: %s\n", key, value)
	}

	for key := range cities {
		fmt.Println("Key:", key)
	}

	for _, value := range cities {
		fmt.Println("Value:", value)
	}

	scoresV1 := map[string]int{"Alice": 90, "Bob": 85, "Charlie": 95}
	for key, value := range scoresV1 {
		if value > 90 {
			fmt.Printf("%s has an excellent score: %d\n", key, value)
		}
	}

	scoresV2 := map[string]int{"Alice": 90, "Bob": 85, "Charlie": 95}
	var toDelete []string
	for key, value := range scoresV2 {
		if value < 90 {
			toDelete = append(toDelete, key)
		}
	}
	for _, key := range toDelete {
		delete(scores, key)
	}
	fmt.Println(scores) // Output: map[Alice:90 Charlie:95]

	numbersV3 := []int{10, 20, 30, 40, 50}
	var filtered []int
	for _, value := range numbersV3 {
		if value > 25 {
			filtered = append(filtered, value)
		}
	}
	fmt.Println(filtered) // Output: [30 40 50]

	numbersV4 := []int{1, 2, 3}
	var doubled []int
	for _, value := range numbersV4 {
		doubled = append(doubled, value*2)
	}
	fmt.Println(doubled) // Output: [2 4 6]

	original := map[string]int{"Alice": 90, "Bob": 85}
	reversed := make(map[int]string)
	for key, value := range original {
		reversed[value] = key
	}
	fmt.Println(reversed) // Output: map[90:Alice 85:Bob]

}
