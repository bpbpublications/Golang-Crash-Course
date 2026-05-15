package main

import "fmt"

func main() {

	var rw ReadWriter = MyFile{}
	rw.Read(nil)  // Output: Reading...
	rw.Write(nil) // Output: Writing...

	var mfd MultiFunctionDevice = OfficeMachine{}
	mfd.Print() // Output: Printing...
	mfd.Scan()  // Output: Scanning...

	var c C = MyType{}
	c.MethodA() // Output: MethodA
	c.MethodB() // Output: MethodB
	c.MethodC() // Output: MethodC

}

type InterfaceA interface {
	MethodA()
}

type InterfaceB interface {
	InterfaceA // Embedding InterfaceA
	MethodB()
}

type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}

type ReadWriter interface {
	Reader // Embedding Reader
	Writer // Embedding Writer
}

type MyFile struct{}

func (f MyFile) Read(p []byte) (n int, err error) {
	fmt.Println("Reading...")
	return 0, nil
}

func (f MyFile) Write(p []byte) (n int, err error) {
	fmt.Println("Writing...")
	return len(p), nil
}

type Printer interface {
	Print()
}

type Scanner interface {
	Scan()
}

type MultiFunctionDevice interface {
	Printer
	Scanner
}

type OfficeMachine struct{}

func (o OfficeMachine) Print() {
	fmt.Println("Printing...")
}

func (o OfficeMachine) Scan() {
	fmt.Println("Scanning...")
}

type A interface {
	MethodA()
}

type B interface {
	A
	MethodB()
}

type C interface {
	B
	MethodC()
}

type MyType struct{}

func (m MyType) MethodA() {
	fmt.Println("MethodA")
}

func (m MyType) MethodB() {
	fmt.Println("MethodB")
}

func (m MyType) MethodC() {
	fmt.Println("MethodC")
}
