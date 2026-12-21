package client

import (
	"bytes"
	"io"
	"net/http"
	"sync"
)

type etagEntry struct {
	etag   string
	header http.Header
	body   []byte
}

// DefaultETagMaxEntries is the default cache entry cap for ETagTransport.
const DefaultETagMaxEntries = 1000

// ETagTransport is an http.RoundTripper that caches GET responses with an ETag
// header in memory, sends If-None-Match on subsequent requests, and replays the
// cached body when the server answers 304 Not Modified.
type ETagTransport struct {
	Base http.RoundTripper
	// MaxEntries bounds the number of cached URLs. Zero uses DefaultETagMaxEntries;
	// a negative value disables caching.
	MaxEntries int

	mu    sync.RWMutex
	cache map[string]etagEntry
}

// NewETagTransport wraps base (or http.DefaultTransport when nil) with ETag caching.
func NewETagTransport(base http.RoundTripper) *ETagTransport {
	if base == nil {
		base = http.DefaultTransport
	}
	return &ETagTransport{
		Base:  base,
		cache: make(map[string]etagEntry),
	}
}

// RoundTrip executes req with conditional If-None-Match caching for GET requests.
func (t *ETagTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	if req.Method != http.MethodGet {
		return base.RoundTrip(req)
	}

	key := req.URL.String()
	t.mu.RLock()
	cached, hasCached := t.cache[key]
	t.mu.RUnlock()

	outReq := req
	if hasCached && cached.etag != "" {
		outReq = req.Clone(req.Context())
		outReq.Header.Set("If-None-Match", cached.etag)
	}

	resp, err := base.RoundTrip(outReq)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotModified && hasCached {
		resp.Body.Close()
		hdr := cached.header.Clone()
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     hdr,
			Body:       io.NopCloser(bytes.NewReader(cached.body)),
			Request:    req,
		}, nil
	}

	if resp.StatusCode == http.StatusOK && t.MaxEntries >= 0 {
		if etag := resp.Header.Get("ETag"); etag != "" {
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				return nil, err
			}
			maxEntries := t.MaxEntries
			if maxEntries == 0 {
				maxEntries = DefaultETagMaxEntries
			}
			t.mu.Lock()
			if t.cache == nil {
				t.cache = make(map[string]etagEntry)
			}
			if _, exists := t.cache[key]; !exists && len(t.cache) >= maxEntries {
				// ponytail: simple reset eviction; swap for LRU if hit-rate metrics demand it.
				clear(t.cache)
			}
			t.cache[key] = etagEntry{
				etag:   etag,
				header: resp.Header.Clone(),
				body:   body,
			}
			t.mu.Unlock()
			resp.Body = io.NopCloser(bytes.NewReader(body))
		}
	}

	return resp, nil
}
