package main

import (
	"errors"
	"fmt"
)

func validateFields(name string, age int) error {
	var errs []error
	if name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if age < 18 {
		errs = append(errs, errors.New("age must be at least 18"))
	}
	return errors.Join(errs...)
}

func main() {
	err := validateFields("", 15)
	if err != nil {
		fmt.Println("Validation errors:", err)
	}
}
