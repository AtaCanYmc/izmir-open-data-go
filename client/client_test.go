package client

import (
	"context"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientGet(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Expected Authorization header, got: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true}`))
	}))
	defer mockServer.Close()

	client := NewClient(WithAPIKey("test-key"), WithHTTPClient(mockServer.Client()))
	client.BaseURL = mockServer.URL + "/"

	type response struct {
		Success bool `json:"success"`
	}

	res, err := Get[response](context.Background(), client, "test")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !res.Success {
		t.Errorf("Expected success to be true")
	}
}
