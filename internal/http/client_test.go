package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestClient_Post_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ReturnCode":    0,
			"ReturnMessage": "OK",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, 30*time.Second)
	defer client.Close()

	ctx := context.Background()
	var result map[string]interface{}
	err := client.Post(ctx, "/", map[string]string{"key": "value"}, &result)

	assert.NoError(t, err)
	assert.Equal(t, float64(0), result["ReturnCode"])
}

func TestClient_Post_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, 30*time.Second)
	defer client.Close()

	ctx := context.Background()
	var result map[string]interface{}
	err := client.Post(ctx, "/", map[string]string{"key": "value"}, &result)

	assert.Error(t, err)
}

func TestClient_Post_ClientError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient(server.URL, 30*time.Second)
	defer client.Close()

	ctx := context.Background()
	var result map[string]interface{}
	err := client.Post(ctx, "/", map[string]string{"key": "value"}, &result)

	assert.Error(t, err)
}

func TestClient_InvalidEndpoint(t *testing.T) {
	client := NewClient("http://invalid:9999", 1*time.Second)
	defer client.Close()

	ctx := context.Background()
	var result map[string]interface{}
	err := client.Post(ctx, "/", map[string]string{"key": "value"}, &result)

	assert.Error(t, err)
}

func TestClient_WithRetryCount(t *testing.T) {
	client := NewClient("http://testserver", 30*time.Second, WithRetryCount(5))
	assert.Equal(t, 5, client.retryCount)
	client.Close()
}

func TestClient_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, 50*time.Millisecond)
	defer client.Close()

	ctx := context.Background()
	var result map[string]interface{}
	err := client.Post(ctx, "/", map[string]string{"key": "value"}, &result)

	assert.Error(t, err)
}
