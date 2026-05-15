package stringutils

import "strings"

// Exported function
func ToUpper(s string) string {
	return toUpperHelper(s)
}

// Unexported helper function
func toUpperHelper(s string) string {
	return strings.ToUpper(s)
}
