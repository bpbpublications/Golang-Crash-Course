package main

import "fmt"

func main() {
	//self exercise : try calling all the declared functions and methods
}

type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}

type Printer interface {
	Print()
}

type Document struct {
	Content string
}

func (d Document) Print() {
	fmt.Println(d.Content)
}

type Logger interface {
	Log(message string)
}

func ProcessData(logger Logger) {
	logger.Log("Processing started")
}

func Add(a, b interface{}) interface{} {
	return a.(int) + b.(int)
}

type ReadWriter interface {
	Reader
	Writer
}

func Process(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	default:
		fmt.Println("Unknown type")
	}
}
