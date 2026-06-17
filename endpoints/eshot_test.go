package endpoints

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// mockHTTPClient allows mocking an http.Client.
type mockHTTPClient struct {
	DoFunc func(req *http.Request) (*http.Response, error)
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.DoFunc(req)
}

func TestEshotGetDuragaYaklasanOtobusList(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/iztek/duragayaklasanotobusler/123" {
			t.Errorf("Expected to request '/api/iztek/duragayaklasanotobusler/123', got: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"KalanDurakSayisi": 2,
				"HattinYonu": 1,
				"KoorY": 38.42,
				"BisikletAparatliMi": false,
				"KoorX": 27.14,
				"EngelliMi": true,
				"HatNumarasi": 390,
				"HatAdi": "TINAZTEPE - BORNOVA METRO",
				"OtobusId": 1001
			}
		]`))
	}))
	defer mockServer.Close()

	client := core.NewClient(core.WithHTTPClient(mockServer.Client()))
	client.BaseURL = mockServer.URL + "/api/"

	eshotEndpoint := NewEshotEndpoint(client)

	buses, err := eshotEndpoint.GetDuragaYaklasanOtobusList(context.Background(), 123)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(buses) != 1 {
		t.Fatalf("Expected 1 bus, got %d", len(buses))
	}

	if buses[0].HatNumarasi != 390 {
		t.Errorf("Expected bus 390, got %d", buses[0].HatNumarasi)
	}
}
