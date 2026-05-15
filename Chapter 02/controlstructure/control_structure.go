package main

import "fmt"

func main() {

	var age int = 18
	if age >= 18 {
		fmt.Println("You are eligible to vote.") // Code to execute if the age condition is true
	}

	if age >= 18 {
		fmt.Println("You are eligible to vote.")
	} else {
		fmt.Println("You are not eligible to vote.")
	}

	var marks int = 85
	if marks >= 90 {
		fmt.Println("Grade: A")
	} else if marks >= 75 {
		fmt.Println("Grade: B")
	} else if marks >= 50 {
		fmt.Println("Grade: C")
	} else {
		fmt.Println("Grade: F")
	}

	if temperature := 22; temperature > 30 {
		fmt.Println("It's a hot day.")
	} else {
		fmt.Println("It's a cool day.")
	}

	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Start of the week!")
	case "Friday":
		fmt.Println("Almost weekend!")
	case "Saturday", "Sunday":
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("Just another weekday.")
	}

	temperature := 25
	switch {
	case temperature > 30:
		fmt.Println("It's a hot day.")
	case temperature >= 20 && temperature <= 30:
		fmt.Println("It's a warm day.")
	case temperature < 20:
		fmt.Println("It's a cool day.")
	}

	grade := "B"
	switch grade {
	case "A":
		fmt.Println("Excellent!")
	case "B":
		fmt.Println("Good job!")
		fallthrough
	case "C":
		fmt.Println("You passed.")
	default:
		fmt.Println("Try harder next time.")
	}

	var i interface{} = "Hello"
	switch v := i.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	default:
		fmt.Println("Unknown type")
	}

	count := 1
	for count <= 5 {
		fmt.Println("Count:", count)
		count++
	}

	//uncomment this and try
	/*for {
		fmt.Println("This will print indefinitely.")
	}*/

	index := 0
	for {
		if index >= 3 {
			break
		}
		fmt.Println("Looping:", i)
		index++
	}

	numbers := []int{1, 2, 3, 4, 5}
	for index, value := range numbers {
		fmt.Println("Index:", index, "Value:", value)
	}

	arr := [3]int{10, 20, 30}
	for i, v := range arr {
		fmt.Println("Index:", i, "Value:", v)
	}

	slice := []string{"apple", "banana", "cherry"}
	for i, v := range slice {
		fmt.Println("Index:", i, "Value:", v)
	}

	fruits := map[string]string{"a": "apple", "b": "banana", "c": "cherry"}
	for key, value := range fruits {
		fmt.Println("Key:", key, "Value:", value)
	}

	str := "GoLang"
	for i, char := range str {
		fmt.Printf("Index: %d, Character: %c\n", i, char)
	}

	for i := 0; i < 10; i++ {
		if i == 5 {
			break
		}
		fmt.Println(i)
	}

	for i := 0; i < 5; i++ {
		if i == 2 {
			continue
		}
		fmt.Println(i)
	}

}
