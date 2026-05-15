package main

import (
	"fmt"
	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("my_secret_key")

// Validate a JWT and extract the username
func ValidateJWT(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if err != nil {
		return "", err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims["username"].(string), nil
	} else {
		return "", err
	}
}
func main() {
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NDM0NDAxNTMsInVzZXJuYW1lIjoidmVua2F0ZXNoIn0.d8bYb3WjtzlUvD_iPZWcdgCZ-LCWihomC7I2TXxG-4Q"
	// Step 1: Validate the token
	username, err := ValidateJWT(token)
	if err != nil {
		fmt.Println("Error validating token:", err)
		return
	}
	fmt.Println("Token is valid. Username from token:", username)
}
