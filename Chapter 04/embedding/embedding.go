package main

import "fmt"

func main() {
	myCar := Car{
		Make:  "Ford",
		Model: "Mustang",
		Engine: Engine{
			Horsepower: 450,
			Type:       "V8",
		},
	}

	// Accessing embedded struct fields directly
	fmt.Println("Car details:", myCar)
	fmt.Println("Horsepower:", myCar.Horsepower)

	doc := Document{Title: "Golang Guide"}
	doc.PrintMessage() // Calls the PrintMessage method from Printer

	myBook := Book{
		Title: "Mastering Go",
		Author: Author{
			Name:  "John Smith",
			Email: "john.smith@example.com",
		},
	}

	fmt.Println("Book title:", myBook.Title)
	fmt.Println("Author name:", myBook.Author.Name)

	r := Robot{}
	r.Speak() // Calls the overridden method in Robot, not the method in Speaker

	win := Window{Title: "Living Room", Dimensions: Dimensions{Width: 120, Height: 100}}
	door := Door{Material: "Wood", Dimensions: Dimensions{Width: 80, Height: 200}}

	fmt.Println("Window width:", win.Width)  // Accesses Width from Dimensions
	fmt.Println("Door height:", door.Height) // Accesses Height from Dimensions

	c := C{}
	c.A.Value = 10
	c.B.Value = 20

	// Access requires specifying the embedded struct to avoid ambiguity
	fmt.Println("Value from A:", c.A.Value)
	fmt.Println("Value from B:", c.B.Value)

}

type InnerStruct struct {
	Field1 string
	Field2 int
}

type OuterStruct struct {
	InnerStruct     // Embedded struct
	AdditionalField float64
}

type Engine struct {
	Horsepower int
	Type       string
}

type Car struct {
	Make   string
	Model  string
	Engine // Embedding the Engine struct
}

type Printer struct{}

func (p Printer) PrintMessage() {
	fmt.Println("Printing a message.")
}

type Document struct {
	Title   string
	Printer // Embedded struct
}

type Address struct {
	Street string
	City   string
	Zip    int
}

type Person struct {
	Name    string
	Age     int
	Address Address // Composition: Address is not embedded but included as a field
}

type Author struct {
	Name  string
	Email string
}

type Book struct {
	Title  string
	Author Author // Composition: Author as a part of Book
}

type Speaker struct{}

func (s Speaker) Speak() {
	fmt.Println("Speaking from Speaker.")
}

type Robot struct {
	Speaker // Embedded struct
}

// Method overriding
func (r Robot) Speak() {
	fmt.Println("Speaking from Robot.")
}

type Dimensions struct {
	Width, Height float64
}

type Window struct {
	Title      string
	Dimensions // Embedded struct
}

type Door struct {
	Material   string
	Dimensions // Embedded struct
}

type A struct {
	Value int
}

type B struct {
	Value int
}

type C struct {
	A
	B
}
