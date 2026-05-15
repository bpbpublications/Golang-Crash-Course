package main

func main() {
	ch := make(chan int)
	data := <-ch // Deadlock: No sender is ready
	println(data)
}
