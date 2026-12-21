package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

func TestGet_APIErrorCarriesBodyAndRetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte("  {\"Message\":\"Lutfen gecerli parametre giriniz.\"}\n"))
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"

	_, err := Get[map[string]any](context.Background(), c, "x/y")
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *core.APIError", err)
	}
	if apiErr.StatusCode != 429 || apiErr.Message != "429 Too Many Requests" {
		t.Errorf("status = %d %q", apiErr.StatusCode, apiErr.Message)
	}
	if apiErr.Body != `{"Message":"Lutfen gecerli parametre giriniz."}` {
		t.Errorf("Body = %q", apiErr.Body)
	}
	if apiErr.RetryAfter != 7*time.Second {
		t.Errorf("RetryAfter = %v, want 7s", apiErr.RetryAfter)
	}
	if apiErr.URL != srv.URL+"/x/y" {
		t.Errorf("URL = %q", apiErr.URL)
	}
	if !strings.Contains(err.Error(), "Lutfen gecerli parametre giriniz.") {
		t.Errorf("Error() = %q, want upstream message", err.Error())
	}
}

func TestAPIError_BodyIsCapped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(strings.Repeat("ş", 10000)))
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"

	_, err := Get[any](context.Background(), c, "x")
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v", err)
	}
	if len(apiErr.Body) > maxErrorBody {
		t.Errorf("len(Body) = %d, want <= %d", len(apiErr.Body), maxErrorBody)
	}
	if msg := err.Error(); len(msg) > 300 || !strings.HasSuffix(msg, "...") {
		t.Errorf("Error() not shortened: len %d", len(msg))
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		in   string
		want time.Duration
	}{
		{"", 0},
		{"120", 2 * time.Minute},
		{" 3 ", 3 * time.Second},
		{"-1", 0},
		{"soon", 0},
		{"Mon, 21 Dec 2026 12:00:30 GMT", 30 * time.Second},
		{"Mon, 21 Dec 2026 11:00:00 GMT", 0},
	}
	for _, tt := range tests {
		if got := parseRetryAfter(tt.in, now); got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestMaxResponseBytes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`["aaaaaaaaaa"]`)) // 14 bytes
	}))
	defer srv.Close()

	for _, tt := range []struct {
		limit   int64
		wantErr bool
	}{{0, false}, {14, false}, {13, true}} {
		c := NewClient(WithHTTPClient(srv.Client()), WithMaxResponseBytes(tt.limit))
		c.BaseURL = srv.URL + "/"
		_, err := Get[[]string](context.Background(), c, "x")
		if tt.wantErr != errors.Is(err, ErrResponseTooLarge) {
			t.Errorf("limit %d: err = %v, want ErrResponseTooLarge: %v", tt.limit, err, tt.wantErr)
		}
	}
}

func TestAPIKeyOnlySentToBaseURL(t *testing.T) {
	var gotAuth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = append(gotAuth, r.Header.Get("Authorization"))
		if strings.HasPrefix(r.URL.Path, "/ckan/") {
			w.Write([]byte(`{"success":true,"result":[]}`))
			return
		}
		w.Write([]byte("a;b\n1;2\n"))
	}))
	defer srv.Close()

	c := NewClient(WithAPIKey("secret"), WithHTTPClient(srv.Client()))
	c.CKANBaseURL = srv.URL + "/ckan/"
	if _, err := GetCKAN[[]any](context.Background(), c, "package_list", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := GetCSV(context.Background(), c, srv.URL+"/file.csv", ';'); err != nil {
		t.Fatal(err)
	}
	for i, a := range gotAuth {
		if a != "" {
			t.Errorf("request %d sent Authorization %q", i, a)
		}
	}
}

func TestGet_SlowResponseContextCanceled(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := Get[[]string](ctx, c, "slow")
		done <- err
	}()

	<-started
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Get did not return after context cancellation")
	}
}

func TestGet_SlowBodyContextDeadline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`["partial"`))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-r.Context().Done()
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := Get[[]string](ctx, c, "slow-body")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}
