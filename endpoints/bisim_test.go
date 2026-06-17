package endpoints

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// ExampleGetIstasyonList demonstrates how to fetch Bisim stations.
func ExampleBisimEndpoint_GetIstasyonList() {
	// mock server for example
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"kayit_sayisi": 1, "kayitlar": [{"Adi": "Karsiyaka", "Id": 1}]}`))
	}))
	defer mockServer.Close()

	c := client.NewClient(client.WithHTTPClient(mockServer.Client()))
	c.BaseURL = mockServer.URL + "/"

	bisim := NewBisimEndpoint(c)
	res, err := bisim.GetIstasyonList(context.Background())
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if len(res.Kayitlar) > 0 {
		fmt.Println("İlk İstasyon:", *res.Kayitlar[0].Adi)
	}
	// Output: İlk İstasyon: Karsiyaka
}

func TestBisimEndpoint_GetIstasyonList(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"kayit_sayisi": 1, "kayitlar": [{"Adi": "Kordon", "Id": 2}]}`))
	}))
	defer mockServer.Close()

	c := client.NewClient(client.WithHTTPClient(mockServer.Client()))
	c.BaseURL = mockServer.URL + "/"

	bisim := NewBisimEndpoint(c)
	res, err := bisim.GetIstasyonList(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if res.KayitSayisi != 1 {
		t.Errorf("Expected 1 record, got %d", res.KayitSayisi)
	}
	if len(res.Kayitlar) == 0 || *res.Kayitlar[0].Adi != "Kordon" {
		t.Errorf("Expected Kordon station")
	}
}
