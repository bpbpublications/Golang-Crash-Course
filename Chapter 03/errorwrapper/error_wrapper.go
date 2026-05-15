package main

import (
	"errors"
	"fmt"
)

// FileError represents a custom error type
type FileError struct {
	FileName string
	Err      error
}

// Implement the error interface for FileError
func (e *FileError) Error() string {
	return fmt.Sprintf("file error on %s: %v", e.FileName, e.Err)
}

// Simulated file operation that fails
func someFileOperation() error {
	return errors.New("simulated file operation error")
}

// Function to open a file and return a wrapped error
func openFile(filename string) error {
	err := someFileOperation()
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filename, &FileError{FileName: filename, Err: err})
	}
	return nil
}

func main() {
	err := openFile("example.txt")
	if err != nil {
		fmt.Println("Error:", err)

		// Unwrapping to check for FileError
		var fileErr *FileError
		if errors.As(err, &fileErr) {
			fmt.Println("Unwrapped FileError:", fileErr)
		}
	}
}
