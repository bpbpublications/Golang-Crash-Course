package main

import (
	"encoding/json"
	"fmt"
)

func main() {

	p := Person{Name: "Alice", Age: 28, Address: "789 Maple Ave"}
	fmt.Println("Name:", p.Name) // Accessing a field

	p.Age = 29 // Modifying a field
	fmt.Println("Updated Age:", p.Age)

	var defaultPerson Person
	fmt.Println("Default Person:", defaultPerson)

	student := struct {
		FirstName string
		LastName  string
		Grade     int
	}{
		FirstName: "Emma",
		LastName:  "Johnson",
		Grade:     10,
	}

	fmt.Println("Student:", student)

	emp := Employee{
		Name: "Michael",
		Age:  35,
		Address: Address{
			Street: "12 Oak Blvd",
			City:   "Springfield",
			Zip:    12345,
		},
	}
	fmt.Println("Employee Details:", emp)
	fmt.Println("City:", emp.Address.City) // Accessing nested struct field

	u := User{Username: "john_doe", Email: "john@example.com"}
	jsonData, _ := json.Marshal(u)
	fmt.Println(string(jsonData)) // Output: {"username":"john_doe","email":"john@example.com"}

	prod := Product{Name: "Laptop", price: 1200.99}
	fmt.Println("Product Name:", prod.Name)
	// fmt.Println("Product Price:", prod.price) // This would cause a compilation error

	circle := Circle{Radius: 5}
	diameter := CalculateDiameter(circle)
	fmt.Println("Diameter of the circle:", diameter)

	rect := Rectangle{Width: 10, Height: 5}
	fmt.Println("Perimeter of the rectangle:", rect.Perimeter())

	acc := &Account{Balance: 100}
	acc.Deposit(50).Withdraw(30).Deposit(20)
	fmt.Println("Final Balance:", acc.Balance)

	myBook := Book{
		Title:  "The Go Programming Language",
		Author: "Alan A. A. Donovan and Brian W. Kernighan",
	}

	// Call the GetSummary method
	summary := myBook.GetSummary()
	fmt.Println(summary)

	proc := Processor{Data: "Hello, Go!"}
	result := proc.Process(func(input string) string {
		return input + " - Processed"
	})
	fmt.Println(result)

	per := Person{Name: "Alice", Age: 25}
	ptr := &per // Get the pointer to the struct

	fmt.Println("Pointer address:", ptr)
	fmt.Println("Name through pointer:", ptr.Name)

	myCar := Car{Make: "Toyota", Model: "Corolla", Year: 2020}
	fmt.Println("Original Year:", myCar.Year)

	updateYear(&myCar, 2023) // Pass the pointer to the struct
	fmt.Println("Updated Year:", myCar.Year)

	bookPtr := &BookNew{Title: "Go in Action", Author: "William Kennedy", Pages: 300}
	fmt.Println("Book pointer:", bookPtr)
	fmt.Println("Book title through pointer:", bookPtr.Title)

	rectNew := Rectangle{Width: 4, Height: 3}
	fmt.Println("Before scaling:", rectNew)

	scaleRectangle(&rectNew, 2) // Passing the pointer
	fmt.Println("After scaling:", rectNew)

	count := Counter{Value: 0}
	count.Increment() // Method modifies the original struct
	fmt.Println("Counter value after increment:", count.Value)

	p1 := &Person{Name: "John", Age: 30}
	p2 := p1 // p2 also points to the same Person as p1

	p2.Age = 35
	fmt.Println("Age through p1:", p1.Age) // Output: 35
	fmt.Println("Age through p2:", p2.Age) // Output: 35

}

type Person struct {
	Name    string
	Age     int
	Address string
}

type Address struct {
	Street string
	City   string
	Zip    int
}

type Employee struct {
	Name    string
	Age     int
	Address Address // Nested struct
}

type User struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

type Product struct {
	Name  string  // Exported field
	price float64 // Unexported field
}

type Circle struct {
	Radius float64
}

func CalculateDiameter(c Circle) float64 {
	return c.Radius * 2
}

// Method to calculate the area of the circle
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Account struct {
	Balance float64
}

func (a *Account) Deposit(amount float64) *Account {
	a.Balance += amount
	return a
}

func (a *Account) Withdraw(amount float64) *Account {
	if a.Balance >= amount {
		a.Balance -= amount
	} else {
		fmt.Println("Insufficient funds")
	}
	return a
}

type Book struct {
	Title  string
	Author string
}

func (b Book) GetSummary() string {
	return fmt.Sprintf("%s by %s", b.Title, b.Author)
}

type Math struct{}

func (m Math) Add(a int, b int) int {
	return a + b
}

func (m Math) AddThree(a int, b int, c int) int {
	return a + b + c
}

type Processor struct {
	Data string
}

func (p Processor) Process(f func(string) string) string {
	return f(p.Data)
}

type Car struct {
	Make  string
	Model string
	Year  int
}

func updateYear(c *Car, newYear int) {
	c.Year = newYear // Modify the Year field directly through the pointer
}

type BookNew struct {
	Title  string
	Author string
	Pages  int
}

func scaleRectangle(r *Rectangle, scale float64) {
	r.Width *= scale
	r.Height *= scale
}

type Counter struct {
	Value int
}

func (c *Counter) Increment() {
	c.Value++
}
