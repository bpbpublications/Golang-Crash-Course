package main

import (
	"fmt"
)

// ValidationError defines a custom error for input validation.
type ValidationError struct {
	Field   string
	Problem string
}

// Error method implementation for ValidationError.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: field %s - %s", e.Field, e.Problem)
}

func validateAge(age int) error {
	if age < 18 {
		return &ValidationError{
			Field:   "Age",
			Problem: "must be at least 18",
		}
	}
	return nil
}

func main() {
	err := validateAge(15)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
