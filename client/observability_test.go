package client

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestWithLogger(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`["ok"]`))
	}))
	defer srv.Close()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	c := NewClient(WithHTTPClient(srv.Client()), WithLogger(logger))
	c.BaseURL = srv.URL + "/"

	if _, err := Get[[]string](context.Background(), c, "ping"); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "izmir request completed") || !strings.Contains(out, "status=200") {
		t.Fatalf("unexpected log output: %q", out)
	}
}

func TestETagTransport(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Write([]byte(`["cached-value"]`))
	}))
	defer srv.Close()

	hc := &http.Client{Transport: NewETagTransport(srv.Client().Transport)}
	c := NewClient(WithHTTPClient(hc))
	c.BaseURL = srv.URL + "/"

	first, err := Get[[]string](context.Background(), c, "items")
	if err != nil || len(first) != 1 || first[0] != "cached-value" {
		t.Fatalf("first = %v, %v", first, err)
	}
	second, err := Get[[]string](context.Background(), c, "items")
	if err != nil || len(second) != 1 || second[0] != "cached-value" {
		t.Fatalf("second = %v, %v", second, err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits = %d, want 2 (1 initial + 1 304 revalidation)", hits.Load())
	}
}

func TestETagTransport_MaxEntriesBound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"e1"`)
		w.Write([]byte(`["ok"]`))
	}))
	defer srv.Close()

	et := NewETagTransport(srv.Client().Transport)
	et.MaxEntries = 2
	c := NewClient(WithHTTPClient(&http.Client{Transport: et}))
	c.BaseURL = srv.URL + "/"

	for _, p := range []string{"a", "b", "c"} {
		if _, err := Get[[]string](context.Background(), c, p); err != nil {
			t.Fatal(err)
		}
	}
	et.mu.RLock()
	n := len(et.cache)
	et.mu.RUnlock()
	if n > 2 {
		t.Fatalf("cache len = %d, want <= 2", n)
	}
}
