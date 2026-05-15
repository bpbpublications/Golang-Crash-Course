package main

import (
	"fmt"
	"sync"
)

var (
	balance int
	mu      sync.Mutex
)

func deposit(amount int, wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock()
	balance += amount
	mu.Unlock()
}

func withdraw(amount int, wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock()
	balance -= amount
	mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	balance = 100

	wg.Add(2)
	go deposit(50, &wg)
	go withdraw(30, &wg)

	wg.Wait()
	fmt.Println("Final Balance:", balance)
}
