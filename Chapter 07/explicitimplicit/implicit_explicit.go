package main

import "fmt"

func main() {
	var p Printer
	doc := Document{Content: "Hello, World!"}
	p = doc   // Implicit satisfaction
	p.Print() // Output: Hello, World!

	var r Reader = File{}
	var w Writer = File{}

	fmt.Println(r.Read(nil))  // Output: 0 <nil>
	fmt.Println(w.Write(nil)) // Output: 0 <nil>

}

type Printer interface {
	Print()
}

type Document struct {
	Content string
}

// Document implements the Print method, satisfying Printer
func (d Document) Print() {
	fmt.Println(d.Content)
}

type Logger interface {
	Log(message string)
}

type ConsoleLogger struct{}

func (c ConsoleLogger) Log(message string) {
	fmt.Println("Log:", message)
}

// No need for 'implements Logger'

type Counter struct {
	Value int
}

// Counter unintentionally satisfies Logger due to the Log method
func (c Counter) Log(message string) {
	fmt.Println("Counter:", c.Value, "Message:", message)
}

type PrinterV1 interface {
	Print()
	Scan()
}

type SimplePrinter struct{}

func (s SimplePrinter) Print() {
	fmt.Println("Printing...")
}

type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}

type File struct{}

func (f File) Read(p []byte) (n int, err error) {
	return 0, nil
}

func (f File) Write(p []byte) (n int, err error) {
	return len(p), nil
}

type ReadWriter interface {
	Reader
	Writer
}

func Process(rw ReadWriter) {
	rw.Read(nil)
	rw.Write(nil)
}
