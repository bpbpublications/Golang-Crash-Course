package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserCreationFlow(t *testing.T) {
	// Start a real HTTP server
	server := httptest.NewServer(http.HandlerFunc(CreateUserHandler))
	defer server.Close()

	reqBody := `{"name": "Venkatesh", "email": "venkateshjramesh@gmail.com"}`
	req, _ := http.NewRequest("POST", server.URL, strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Validate response
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var user User
	json.NewDecoder(resp.Body).Decode(&user)

	assert.Equal(t, "Venkatesh", user.Name)
	assert.Equal(t, "venkateshjramesh@gmail.com", user.Email)

	// Validate mock DB state (side effect)
	savedUser, exists := mockDB["venkateshjramesh@gmail.com"]
	assert.True(t, exists)
	assert.Equal(t, "Venkatesh", savedUser.Name)
}
