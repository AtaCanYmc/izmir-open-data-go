package endpoints

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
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

	client_inst := client.NewClient(client.WithHTTPClient(mockServer.Client()))
	client_inst.BaseURL = mockServer.URL + "/api/"

	eshotEndpoint := NewEshotEndpoint(client_inst)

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

func TestEshotGetYakinDurakList(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/ibb/cbs/noktayayakinduraklar" {
			t.Errorf("path = %q", r.URL.Path)
		}
		q := r.URL.Query()
		want := map[string]string{"x": "27.1287", "y": "38.4192", "inCoordSys": "EPSG:4326", "outCoordSys": "EPSG:4326"}
		for k, v := range want {
			if got := q.Get(k); got != v {
				t.Errorf("query %s = %q, want %q", k, got, v)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"durakId":"10102","enlem":38.419900555065,"adi":"İskele","mesafe":104.49325772747,"boylam":27.127900434745}]`))
	}))
	defer mockServer.Close()

	c := client.NewClient(client.WithHTTPClient(mockServer.Client()))
	c.BaseURL = mockServer.URL + "/api/"
	e := NewEshotEndpoint(c)

	res, err := e.GetYakinDurakList(context.Background(), 38.4192, 27.1287)
	if err != nil {
		t.Fatalf("GetYakinDurakList: %v", err)
	}
	if len(res) != 1 || res[0].DurakID != "10102" || res[0].Adi != "İskele" || res[0].Mesafe < 104 || res[0].Enlem < 38 {
		t.Errorf("got %+v", res)
	}

	for _, bad := range [][2]float64{{91, 27}, {38, 181}, {math.NaN(), 27}} {
		if _, err := e.GetYakinDurakList(context.Background(), bad[0], bad[1]); err == nil {
			t.Errorf("GetYakinDurakList(%v, %v): want error", bad[0], bad[1])
		}
	}
}
