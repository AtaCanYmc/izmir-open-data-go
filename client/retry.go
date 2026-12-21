package client

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// RetryPolicy controls retries of failed requests. All requests are GETs, so
// retrying them is safe. The zero value disables retries.
//
// A request is retried after a network error, or after a 408, 429, 500, 502,
// 503 or 504 response. Other errors, including other 4xx responses, decode
// errors and a cancelled or expired context, are returned at once.
//
// The delay before retry n (counting from 0) is a random duration between 0
// and BaseDelay*2^n, capped at MaxDelay. When the server sends Retry-After,
// that delay is used instead; if it is longer than MaxDelay the error is
// returned without retrying.
// If the caller's context ends during retries, the returned error preserves
// both the last request error and the context error for errors.As and errors.Is.
type RetryPolicy struct {
	// MaxRetries is how many times a request is retried after the first
	// attempt. Zero disables retries.
	MaxRetries int
	// BaseDelay is the backoff unit; zero means 500ms.
	BaseDelay time.Duration
	// MaxDelay caps a single delay; zero means 30s.
	MaxDelay time.Duration
}

// next reports whether to retry after attempt (counting from 0) failed with
// err, and how long to wait first.
func (p RetryPolicy) next(ctx context.Context, attempt int, err error) (time.Duration, bool) {
	if attempt >= p.MaxRetries || ctx.Err() != nil || !retryable(err) {
		return 0, false
	}
	base, maxDelay := p.BaseDelay, p.MaxDelay
	if base <= 0 {
		base = 500 * time.Millisecond
	}
	if maxDelay <= 0 {
		maxDelay = 30 * time.Second
	}

	var apiErr *core.APIError
	if errors.As(err, &apiErr) && apiErr.RetryAfter > 0 {
		if apiErr.RetryAfter > maxDelay {
			return 0, false
		}
		return apiErr.RetryAfter, true
	}

	ceiling := maxDelay
	if attempt < 30 { // avoid overflow; 2^30 * base exceeds any sane cap
		if d := base << attempt; d > 0 && d < ceiling {
			ceiling = d
		}
	}
	return time.Duration(rand.Int64N(int64(ceiling) + 1)), true
}

// retryable reports whether err is worth another attempt.
// The caller's context is checked separately, so a per-attempt timeout from
// http.Client.Timeout is retried while the context is still live.
func retryable(err error) bool {
	var apiErr *core.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusRequestTimeout, http.StatusTooManyRequests,
			http.StatusInternalServerError, http.StatusBadGateway,
			http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
		return false
	}
	// Anything else from doOnce is a transport error, except a request that
	// could not be built, which fails the same way every time.
	return !errors.Is(err, errBadRequest)
}

// errBadRequest marks request-construction failures, which never succeed on retry.
var errBadRequest = errors.New("client: cannot build request")

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
