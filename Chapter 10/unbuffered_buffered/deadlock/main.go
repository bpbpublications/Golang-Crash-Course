package main

func main() {
	ch := make(chan int, 1)
	ch <- 42
	ch <- 43 // Deadlock: Buffer is full, no receiver to consume values
}
