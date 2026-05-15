package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetWelcomeMessage(t *testing.T) {
	mockRepo := &MockUserRepo{
		users: map[int]*User{
			1: {ID: 1, Name: "Alice", Email: "alice@example.com"},
		},
	}

	service := UserService{repo: mockRepo}

	msg := service.GetWelcomeMessage(1)
	assert.Equal(t, "Welcome, Alice!", msg)

	msgNotFound := service.GetWelcomeMessage(2)
	assert.Equal(t, "User not found", msgNotFound)
}
