package main

import "fmt"

func main() {
	p1 := Point{X: 10, Y: 20}
	p2 := Point{X: 10, Y: 20}
	p3 := Point{X: 15, Y: 25}

	fmt.Println("p1 == p2:", p1 == p2) // true
	fmt.Println("p1 == p3:", p1 == p3) // false

	//d1 := Data{ID: 1, Info: []string{"Go", "Lang"}}
	//d2 := Data{ID: 1, Info: []string{"Go", "Lang"}}

	// fmt.Println(d1 == d2) // Compilation error: slice can only be compared to nil

	fmt.Println(areSlicesEqual([]string{"apple", "banana", "cherry"}, []string{"apple", "banana", "cherry"}))

	user1 := User{Name: "Alice", Age: 30}
	user2 := user1 // Copy of user1

	user2.Name = "Bob"

	fmt.Println("User 1:", user1) // Output: User 1: {Alice 30}
	fmt.Println("User 2:", user2) // Output: User 2: {Bob 30}

	p1New := Profile{Username: "JohnDoe", Tags: []string{"golang", "coding"}}
	p2New := p1New // Shallow copy

	p2New.Tags[0] = "java"                     // Modifies the shared slice
	fmt.Println("Profile 1 Tags:", p1New.Tags) // Output: [java coding]
	fmt.Println("Profile 2 Tags:", p2New.Tags) // Output: [java coding]

	p2New = deepCopyProfile(p1New)
	p2New.Tags[0] = "python"
	fmt.Println("Profile 1 Tags:", p1New.Tags) // Output: [golang coding]
	fmt.Println("Profile 2 Tags:", p2New.Tags) // Output: [python coding]

}

type Point struct {
	X int
	Y int
}

type Data struct {
	ID   int
	Info []string // Slices are not comparable
}

func areSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type User struct {
	Name string
	Age  int
}

type Profile struct {
	Username string
	Tags     []string // Slice field
}

func deepCopyProfile(p Profile) Profile {
	copiedTags := make([]string, len(p.Tags))
	copy(copiedTags, p.Tags)
	return Profile{
		Username: p.Username,
		Tags:     copiedTags,
	}
}
