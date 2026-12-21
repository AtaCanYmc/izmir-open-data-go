package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

type damStatus struct {
	Date string `json:"date"`
	Data []struct {
		OccupancyRate float64 `json:"occupancyRate"`
	} `json:"data"`
	OK bool `json:"ok"`
}

func openDataClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := NewClient(WithAPIKey("secret"), WithHTTPClient(srv.Client()))
	c.OpenDataBaseURL = srv.URL + "/"
	return c
}

func TestGetOpenData_Success(t *testing.T) {
	c := openDataClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/AcikVeriIzsuApi/DamWaterStatus" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.RawQuery != "date=2026-12-18&lang=tr" {
			t.Errorf("query = %q, want sorted with empty values dropped", r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("API key sent to the Open Data host")
		}
		w.Write([]byte(`{"date":"2026-12-18","data":[{"occupancyRate":38.96}],"statusCode":200,"ok":true,"errorMessage":null}`))
	})

	res, err := GetOpenData[damStatus](context.Background(), c, "/AcikVeriIzsuApi/DamWaterStatus",
		map[string]string{"lang": "tr", "date": "2026-12-18", "empty": ""})
	if err != nil {
		t.Fatal(err)
	}
	if res.Date != "2026-12-18" || !res.OK || len(res.Data) != 1 || res.Data[0].OccupancyRate != 38.96 {
		t.Errorf("got %+v", res)
	}
}

func TestGetOpenData_EnvelopeError(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantMsg    string
	}{
		{"status from envelope", `{"data":null,"statusCode":404,"ok":false,"errorMessage":"Kayıt bulunamadı"}`, 404, "Kayıt bulunamadı"},
		{"invalid status becomes 502", `{"statusCode":200,"ok":false,"errorMessage":"hata"}`, 502, "hata"},
		{"no message", `{"ok":false}`, 502, "Open Data API error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := openDataClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(tt.body))
			})
			_, err := GetOpenData[damStatus](context.Background(), c, "X", nil)
			var apiErr *core.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *core.APIError", err)
			}
			if apiErr.StatusCode != tt.wantStatus || apiErr.Message != tt.wantMsg || apiErr.URL == "" {
				t.Errorf("got %d %q url=%q", apiErr.StatusCode, apiErr.Message, apiErr.URL)
			}
		})
	}
}

func TestGetOpenData_HTTPError(t *testing.T) {
	c := openDataClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`"date parametresi YYYY-MM-DD biçiminde olmalıdır."`))
	})
	_, err := GetOpenData[damStatus](context.Background(), c, "X", map[string]string{"date": "x"})
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 || apiErr.Body == "" {
		t.Fatalf("err = %v", err)
	}
}

func TestGetOpenData_NonObjectResponse(t *testing.T) {
	c := openDataClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[1,2,3]`))
	})
	res, err := GetOpenData[[]int](context.Background(), c, "X", nil)
	if err != nil || len(res) != 3 {
		t.Fatalf("got %v, %v", res, err)
	}
}

func TestGetOpenData_RejectsUnsafePaths(t *testing.T) {
	c := NewClient()
	for _, p := range []string{"", "/", "../x", "a/../b", "a?x=1", "a#f", "https://evil.example/x", `a\b`} {
		if _, err := GetOpenData[any](context.Background(), c, p, nil); err == nil {
			t.Errorf("path %q: want error", p)
		}
	}
}
