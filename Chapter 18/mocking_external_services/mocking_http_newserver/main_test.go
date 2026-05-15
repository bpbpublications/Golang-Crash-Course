package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNotifyExternalService(t *testing.T) {
	// Step 1: Create a mock downstream server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"sent"}`)
	}))
	defer ts.Close()

	// Step 2: Test the client against the mock server
	status, err := NotifyExternalService(ts.URL)

	// Step 3: Assert the results
	assert.NoError(t, err)
	assert.Equal(t, "sent", status)
}
