package mathutils

// Add is an exported function
func Add(a, b int) int {
	return a + b
}

// subtract is an unexported function
func subtract(a, b int) int {
	return a - b
}
