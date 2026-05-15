package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	PrintShapeDetails(rect)

	shape := NewRectangle(10, 5)
	fmt.Println("Area:", shape.Area()) // Output: Area: 50

	logger := &MockLogger{}
	logger.Log("Test message")
	fmt.Println(logger.Messages) // Output: [Test message]

	var g Greeter = Person{Name: "Alice"}
	fmt.Printf("Type: %T\n", g) // Output: Type: main.Person

	var s Shape
	s = Rectangle{Width: 10, Height: 5} // s now holds a Rectangle
	fmt.Println(s.Area())

	c := CircleV1{Radius: 5}
	r := RectangleV1{Width: 10, Height: 5}

	PrintArea(c) // Output: Area: 78.5
	PrintArea(r) // Output: Area: 50

	var reader io.Reader = strings.NewReader("Hello, World!")
	data := make([]byte, 5)
	reader.Read(data)
	fmt.Println(string(data)) // Output: Hello

	p := Person{Name: "Alice"}
	fmt.Println(p) // Output: Person(Name: Alice)

}

func PrintShapeDetails(s Shape) {
	fmt.Println("Area:", s.Area())
	fmt.Println("Perimeter:", s.Perimeter())
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Shape interface {
	Area() float64
	Perimeter() float64
}

func NewRectangle(width, height float64) Shape {
	return Rectangle{Width: width, Height: height}
}

type Logger interface {
	Log(message string)
}

type MockLogger struct {
	Messages []string
}

func (m *MockLogger) Log(message string) {
	m.Messages = append(m.Messages, message)
}

type Greeter interface {
	Greet()
}

type Person struct {
	Name string
}

func (p Person) Greet() {
	fmt.Println("Hello,", p.Name)
}

type ShapeV1 interface {
	AreaV1() float64
}

type CircleV1 struct {
	Radius float64
}

func (c CircleV1) AreaV1() float64 {
	return 3.14 * c.Radius * c.Radius
}

type RectangleV1 struct {
	Width, Height float64
}

func (r RectangleV1) AreaV1() float64 {
	return r.Width * r.Height
}

func PrintArea(s ShapeV1) {
	fmt.Println("Area:", s.AreaV1())
}

type PersonV1 struct {
	Name string
}

func (p PersonV1) String() string {
	return fmt.Sprintf("Person(Name: %s)", p.Name)
}
