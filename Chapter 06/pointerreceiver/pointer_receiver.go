package main

import "fmt"

func main() {
	count := Counter{Value: 10}
	count.Increment()
	fmt.Println("Updated Value:", count.Value) // Output: 11

	rect := Rectangle{Width: 10, Height: 5}
	rect.Scale(2)
	fmt.Println(rect) // Output: {10 5} (unchanged)

	rectV1 := RectangleV1{Width: 10, Height: 5}
	rectV1.ScaleV1(2)
	fmt.Println(rectV1) // Output: {20 10} (modified)

	acc := &Account{Balance: 100}
	acc.Deposit(50).Withdraw(30).Deposit(20)
	fmt.Println("Final Balance:", acc.Balance) // Output: 140

	stack := &Stack{}
	stack.Push(10)
	stack.Push(20)
	fmt.Println(stack.Pop()) // Output: 20
	fmt.Println(stack.Pop()) // Output: 10

	rectV2 := RectangleV2{Width: 10, Height: 5}
	rectV2.Resize(20, 10)
	fmt.Println("Resized Rectangle:", rectV2) // Output: {20 10}

	countV1 := CounterV1{Value: 10}
	countV1.Increment()
	fmt.Println(countV1.Value) // Output: 10 (unchanged)

	// Create the head node
	head := &Node{Value: 1}

	// Add nodes using AddNext
	head.AddNext(2)
	head.Next.AddNext(3)

	// Print the linked list
	current := head
	for current != nil {
		fmt.Printf("%d -> ", current.Value)
		current = current.Next
	}
	fmt.Println("nil")
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

type Counter struct {
	Value int
}

// Increment increases the value by 1
func (c *Counter) Increment() {
	c.Value++
}

type RectangleV1 struct {
	Width, Height float64
}

func (r *RectangleV1) ScaleV1(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

type BankAccount struct {
	Balance float64
}

func (b *BankAccount) Deposit(amount float64) {
	b.Balance += amount
}

func (b *BankAccount) Withdraw(amount float64) bool {
	if b.Balance >= amount {
		b.Balance -= amount
		return true
	}
	return false
}

type BigStruct struct {
	Data [1000]int
}

func (b *BigStruct) Process() {
	b.Data[0] = 1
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
	}
	return a
}

type Stack struct {
	Elements []int
}

func (s *Stack) Push(value int) {
	s.Elements = append(s.Elements, value)
}

func (s *Stack) Pop() int {
	if len(s.Elements) == 0 {
		return -1 // Indicate empty stack
	}
	value := s.Elements[len(s.Elements)-1]
	s.Elements = s.Elements[:len(s.Elements)-1]
	return value
}

type RectangleV2 struct {
	Width, Height float64
}

func (r *RectangleV2) Resize(newWidth, newHeight float64) {
	r.Width = newWidth
	r.Height = newHeight
}

type CounterV1 struct {
	Value int
}

func (c CounterV1) Increment() {
	c.Value++
}

type Node struct {
	Value int
	Next  *Node
}

func (n *Node) AddNext(value int) {
	if n == nil {
		fmt.Println("Cannot add to a nil node")
		return
	}
	n.Next = &Node{Value: value}
}
