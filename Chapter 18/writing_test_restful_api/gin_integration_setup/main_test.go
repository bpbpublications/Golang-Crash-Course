package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreateUserIntegration(t *testing.T) {
	// Setup Gin router and route
	router := gin.Default()
	router.POST("/users", CreateUser)

	// JSON payload
	payload := `{"name": "Venkatesh", "email": "venkateshjramesh@gmail.com"}`
	req, _ := http.NewRequest("POST", "/users", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	// Record the response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "Venkatesh")
	assert.Contains(t, w.Body.String(), "venkateshjramesh@gmail.com")
}
