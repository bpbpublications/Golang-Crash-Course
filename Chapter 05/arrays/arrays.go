package main

import "fmt"

func main() {
	var names = [3]string{"Alice", "Bob", "Charlie"}
	fmt.Println(names)

	scores := [4]int{10, 20, 30, 40}
	fmt.Println(scores)

	primes := [...]int{2, 3, 5, 7, 11}
	fmt.Println(primes) // Output: [2 3 5 7 11]

	numbers := [3]int{10, 20, 30}
	fmt.Println(numbers[0]) // Output: 10

	numbers[1] = 50
	fmt.Println(numbers) // Output: [10 50 30]

	var uninitializedArray [4]int
	fmt.Println(uninitializedArray) // Output: [0 0 0 0]

	original := [3]int{1, 2, 3}
	copyArr := original
	copyArr[0] = 99
	fmt.Println("Original:", original) // Output: [1 2 3]
	fmt.Println("Copy:", copyArr)      // Output: [99 2 3]

	arr := [5]int{10, 20, 30, 40, 50}
	fmt.Println("Length of array:", len(arr)) // Output: 5

	const constSize = 5
	constArray := [constSize]int{1, 2, 3, 4, 5}
	fmt.Println(constArray) // Output: [1 2 3 4 5]

	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	arr3 := [3]int{4, 5, 6}
	fmt.Println(arr1 == arr2) // Output: true
	fmt.Println(arr1 == arr3) // Output: false

	originalArr := [3]int{1, 2, 3}
	modifyArray(originalArr)
	fmt.Println("Outside function:", originalArr) // Output: [1 2 3]

	arrSlice := [5]int{10, 20, 30, 40, 50}
	slice := arrSlice[1:4] // Includes elements at index 1, 2, and 3
	fmt.Println(slice)     // Output: [20 30 40]

	sliceV1 := []int{1, 2, 3, 4, 5}
	fmt.Println(sliceV1) // Output: [1 2 3 4 5]

	sliceV2 := make([]int, 3, 5)
	fmt.Println(sliceV2)      // Output: [0 0 0]
	fmt.Println(len(sliceV2)) // Output: 3
	fmt.Println(cap(sliceV2)) // Output: 5

	sliceV3 := []int{1, 2, 3}
	sliceV3 = append(sliceV3, 4, 5)
	fmt.Println(sliceV3) // Output: [1 2 3 4 5]

	sliceV4 := []int{1, 2}
	fmt.Println(cap(sliceV4)) // Output: 2
	sliceV4 = append(sliceV4, 3, 4, 5)
	fmt.Println(cap(sliceV4)) // Output: 6 (capacity increases)

	sliceV5 := make([]int, 3, 5)
	fmt.Println("Length:", len(sliceV5))   // Output: 3
	fmt.Println("Capacity:", cap(sliceV5)) // Output: 5

	originalV2 := []int{1, 2, 3, 4, 5}
	subSlice := originalV2[1:4] // Elements at index 1, 2, and 3
	fmt.Println(subSlice)       // Output: [2 3 4]

	subSlice[0] = 99
	fmt.Println(original) // Output: [1 99 3 4 5]

	originalV3 := []int{1, 2, 3}
	duplicate := make([]int, len(originalV3))
	copy(duplicate, originalV3)
	duplicate[0] = 99
	fmt.Println(originalV3) // Output: [1 2 3]
	fmt.Println(duplicate)  // Output: [99 2 3]

	sliceV6 := []int{10, 20, 30, 40, 50}
	sliceV6 = sliceV6[:3]
	fmt.Println(sliceV6) // Output: [10 20 30]

	var nilSlice []int
	fmt.Println(nilSlice == nil) // Output: true
	fmt.Println(len(nilSlice))   // Output: 0
	fmt.Println(cap(nilSlice))   // Output: 0

	emptySlice := make([]int, 0)
	fmt.Println(emptySlice == nil) // Output: false

	sliceV7 := []int{1, 2, 3}
	appended := append(sliceV7, 4)
	appended[0] = 99
	fmt.Println(sliceV7)  // Output: [1 2 3]
	fmt.Println(appended) // Output: [99 2 3 4]

	result := collectInput(10, 20, 30)
	fmt.Println(result) // Output: [10 20 30]

	numbersV1 := []int{1, 2, 3, 4, 5, 6}
	evens := filterEvens(numbersV1)
	fmt.Println(evens) // Output: [2 4 6]

}

func modifyArray(arr [3]int) {
	arr[0] = 100
	fmt.Println("Inside function:", arr) // Output: [100 2 3]
}

func collectInput(inputs ...int) []int {
	return append([]int{}, inputs...)
}

func filterEvens(slice []int) []int {
	result := []int{}
	for _, value := range slice {
		if value%2 == 0 {
			result = append(result, value)
		}
	}
	return result
}
