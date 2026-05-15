package main

import "fmt"

func main() {

	var s Shape                              // Declare a variable of type Shape
	s = Rectangle{Width: 10, Height: 5}      // Rectangle satisfies Shape
	fmt.Println("Area:", s.Area())           // Output: Area: 50
	fmt.Println("Perimeter:", s.Perimeter()) // Output: Perimeter: 30

	var l Logger = ConsoleLogger{} // Implicit implementation
	l.Log("Hello, World!")         // Output: Log: Hello, World!

	//var s Shape
	fmt.Println(s == nil) // Output: true

	var shapes []ShapeV1
	shapes = append(shapes, Circle{Radius: 5}, Square{Side: 4})

	for _, shape := range shapes {
		fmt.Println("Area:", shape.AreaV1())
	}
	// Output:
	// Area: 78.5
	// Area: 16

	PrintAnything(42)
	PrintAnything("Hello")
	PrintAnything([]int{1, 2, 3})

	var device MultiFunctionDevice = OfficeMachine{}
	device.Print() // Output: Printing...
	device.Scan()  // Output: Scanning...

}

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

// Implementing the Area method
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Implementing the Perimeter method
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Printer interface {
	Print(message string)
}

type Logger interface {
	Log(message string)
}

type ConsoleLogger struct{}

func (c ConsoleLogger) Log(message string) {
	fmt.Println("Log:", message)
}

type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}
type ShapeV1 interface {
	AreaV1() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) AreaV1() float64 {
	return 3.14 * c.Radius * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) AreaV1() float64 {
	return s.Side * s.Side
}

func PrintAnything(i interface{}) {
	fmt.Println(i)
}

type PrinterV1 interface {
	Print()
}

type Scanner interface {
	Scan()
}

type MultiFunctionDevice interface {
	PrinterV1
	Scanner
}

type OfficeMachine struct{}

func (o OfficeMachine) Print() {
	fmt.Println("Printing...")
}

func (o OfficeMachine) Scan() {
	fmt.Println("Scanning...")
}
