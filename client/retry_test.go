package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// retryServer answers with the given statuses in turn, then 200 [].
func retryServer(t *testing.T, statuses ...int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(n.Add(1)) - 1
		if i < len(statuses) {
			if statuses[i] == http.StatusTooManyRequests {
				w.Header().Set("Retry-After", "2")
			}
			w.WriteHeader(statuses[i])
			return
		}
		w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func retryClient(srv *httptest.Server, p RetryPolicy, slept *[]time.Duration) *Client {
	c := NewClient(WithHTTPClient(srv.Client()), WithRetry(p))
	c.BaseURL = srv.URL + "/"
	c.sleep = func(ctx context.Context, d time.Duration) error {
		*slept = append(*slept, d)
		return ctx.Err()
	}
	return c
}

func TestRetry_RecoversFromTransientStatuses(t *testing.T) {
	srv, calls := retryServer(t, 503, 429, 502)
	var slept []time.Duration
	c := retryClient(srv, RetryPolicy{MaxRetries: 3, BaseDelay: 100 * time.Millisecond, MaxDelay: 5 * time.Second}, &slept)

	if _, err := Get[[]any](context.Background(), c, "x"); err != nil {
		t.Fatalf("err = %v", err)
	}
	if calls.Load() != 4 || len(slept) != 3 {
		t.Fatalf("calls = %d, sleeps = %v", calls.Load(), slept)
	}
	if slept[0] > 100*time.Millisecond {
		t.Errorf("first backoff %v > BaseDelay", slept[0])
	}
	if slept[1] != 2*time.Second {
		t.Errorf("429 delay = %v, want Retry-After 2s", slept[1])
	}
	if slept[2] > 400*time.Millisecond {
		t.Errorf("third backoff %v > 4*BaseDelay", slept[2])
	}
}

func TestRetry_GivesUpAfterMaxRetries(t *testing.T) {
	srv, calls := retryServer(t, 500, 502, 503, 504)
	var slept []time.Duration
	c := retryClient(srv, RetryPolicy{MaxRetries: 2}, &slept)

	_, err := Get[[]any](context.Background(), c, "x")
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 503 {
		t.Fatalf("err = %v, want last 503 APIError", err)
	}
	if calls.Load() != 3 || len(slept) != 2 {
		t.Errorf("calls = %d, sleeps = %d, want 3 attempts and 2 waits", calls.Load(), len(slept))
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("retry exhaustion must not report context cancellation: %v", err)
	}
}

func TestRetry_NoRetry(t *testing.T) {
	tests := []struct {
		name   string
		policy RetryPolicy
		status int
	}{
		{"disabled by default", RetryPolicy{}, 503},
		{"404 is final", RetryPolicy{MaxRetries: 3}, 404},
		{"400 is final", RetryPolicy{MaxRetries: 3}, 400},
		{"Retry-After beyond MaxDelay", RetryPolicy{MaxRetries: 3, MaxDelay: time.Second}, 429},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, calls := retryServer(t, tt.status, tt.status)
			var slept []time.Duration
			c := retryClient(srv, tt.policy, &slept)
			if _, err := Get[[]any](context.Background(), c, "x"); err == nil {
				t.Fatal("want error")
			}
			if calls.Load() != 1 || len(slept) != 0 {
				t.Errorf("calls = %d, sleeps = %v; want one attempt", calls.Load(), slept)
			}
		})
	}
}

func TestRetry_StopsWhenContextCancelled(t *testing.T) {
	srv, calls := retryServer(t, 503, 503, 503)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := NewClient(WithHTTPClient(srv.Client()), WithRetry(RetryPolicy{MaxRetries: 5}))
	c.BaseURL = srv.URL + "/"
	c.sleep = func(ctx context.Context, d time.Duration) error {
		cancel()
		return sleepCtx(ctx, d)
	}
	_, err := Get[[]any](ctx, c, "x")
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 503 || !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want last 503 APIError and context.Canceled", err)
	}
	if calls.Load() != 1 {
		t.Errorf("calls = %d, want 1", calls.Load())
	}
}

type retryHTTPClientFunc func(*http.Request) (*http.Response, error)

func (f retryHTTPClientFunc) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRetry_DeadlineDuringBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		calls := 0
		c := NewClient(WithRetry(RetryPolicy{MaxRetries: 5}), WithHTTPClient(retryHTTPClientFunc(func(_ *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Status:     "429 Too Many Requests",
				Header:     http.Header{"Retry-After": {"2"}},
				Body:       io.NopCloser(strings.NewReader("rate limited")),
			}, nil
		})))
		_, err := Get[[]any](ctx, c, "x")
		var apiErr *core.APIError
		if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.RetryAfter != 2*time.Second || apiErr.Body != "rate limited" {
			t.Fatalf("err = %v, want last 429 APIError and context.DeadlineExceeded", err)
		}
		if calls != 1 {
			t.Errorf("calls = %d, want 1", calls)
		}
	})
}

func TestRetry_CancelledAfterFailedRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	c := NewClient(WithRetry(RetryPolicy{MaxRetries: 5}), WithHTTPClient(retryHTTPClientFunc(func(_ *http.Request) (*http.Response, error) {
		calls++
		cancel()
		return &http.Response{StatusCode: 503, Status: "503 Service Unavailable", Body: io.NopCloser(strings.NewReader("unavailable"))}, nil
	})))
	_, err := Get[[]any](ctx, c, "x")
	var apiErr *core.APIError
	if !errors.Is(err, context.Canceled) || !errors.As(err, &apiErr) || apiErr.StatusCode != 503 {
		t.Fatalf("err = %v, want last 503 APIError and context.Canceled", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}

func TestRetry_CancelledAsBackoffEnds(t *testing.T) {
	srv, calls := retryServer(t, 503)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := NewClient(WithHTTPClient(srv.Client()), WithRetry(RetryPolicy{MaxRetries: 5}))
	c.BaseURL = srv.URL
	c.sleep = func(_ context.Context, _ time.Duration) error {
		cancel()
		return nil
	}
	_, err := Get[[]any](ctx, c, "x")
	var apiErr *core.APIError
	if !errors.Is(err, context.Canceled) || !errors.As(err, &apiErr) || apiErr.StatusCode != 503 {
		t.Fatalf("err = %v, want last 503 APIError and context.Canceled", err)
	}
	if calls.Load() != 1 {
		t.Errorf("calls = %d, want 1", calls.Load())
	}
}

func TestRetry_PerAttemptTimeout(t *testing.T) {
	calls := 0
	c := NewClient(WithRetry(RetryPolicy{MaxRetries: 1}), WithHTTPClient(retryHTTPClientFunc(func(_ *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return nil, fmt.Errorf("attempt timed out: %w", context.DeadlineExceeded)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("[]"))}, nil
	})))
	c.sleep = func(_ context.Context, _ time.Duration) error { return nil }
	if _, err := Get[[]any](context.Background(), c, "x"); err != nil || calls != 2 {
		t.Errorf("error = %v, calls = %d, want successful retry", err, calls)
	}
}

// flakyTransport fails the first n requests with a network error.
type flakyTransport struct {
	n    atomic.Int32
	fail int32
	next http.RoundTripper
}

func (f *flakyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if f.n.Add(1) <= f.fail {
		return nil, fmt.Errorf("connection reset by peer")
	}
	return f.next.RoundTrip(r)
}

func TestRetry_NetworkErrors(t *testing.T) {
	srv, _ := retryServer(t)
	ft := &flakyTransport{fail: 2, next: srv.Client().Transport}
	var slept []time.Duration
	c := retryClient(srv, RetryPolicy{MaxRetries: 2}, &slept)
	c.HTTPClient = &http.Client{Transport: ft}

	if _, err := Get[[]any](context.Background(), c, "x"); err != nil {
		t.Fatalf("err = %v", err)
	}
	if ft.n.Load() != 3 {
		t.Errorf("attempts = %d, want 3", ft.n.Load())
	}
}

func TestRetry_AppliesToCKANAndCSV(t *testing.T) {
	srv, calls := retryServer(t, 503)
	var slept []time.Duration
	c := retryClient(srv, RetryPolicy{MaxRetries: 1}, &slept)
	if _, err := GetCSV(context.Background(), c, srv.URL+"/f.csv", ';'); err != nil {
		t.Fatalf("GetCSV: %v", err)
	}
	if calls.Load() != 2 {
		t.Errorf("calls = %d, want 2", calls.Load())
	}
}

func TestRetryPolicy_BackoffCeiling(t *testing.T) {
	p := RetryPolicy{MaxRetries: 100, BaseDelay: time.Second, MaxDelay: 10 * time.Second}
	err := &core.APIError{StatusCode: 503}
	for attempt := 0; attempt < 100; attempt++ {
		d, ok := p.next(context.Background(), attempt, err)
		if !ok || d < 0 || d > 10*time.Second {
			t.Fatalf("attempt %d: delay %v, ok %v", attempt, d, ok)
		}
	}
}
