package client

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestJSONResponseLimits(t *testing.T) {
	backends := []struct {
		name string
		body string
		get  func(context.Context, *Client) (any, error)
	}{
		{"OpenAPI", `{"value":1}`, func(ctx context.Context, c *Client) (any, error) {
			return Get[any](ctx, c, "x")
		}},
		{"CKAN", `{"success":true,"result":{"value":1}}`, func(ctx context.Context, c *Client) (any, error) {
			return GetCKAN[any](ctx, c, "x", nil)
		}},
		{"CKAN dump", `{"records":[1]}`, func(ctx context.Context, c *Client) (any, error) {
			return GetCKANDump[any](ctx, c, "x")
		}},
		{"Open Data", `{"ok":true,"data":[1]}`, func(ctx context.Context, c *Client) (any, error) {
			return GetOpenData[any](ctx, c, "x", nil)
		}},
	}
	for _, backend := range backends {
		t.Run(backend.name, func(t *testing.T) {
			tests := []struct {
				name     string
				trailing string
				limit    int64
				wantErr  bool
				tooLarge bool
			}{
				{"unlimited", " \n", 0, false, false},
				{"maximum limit", " \n", math.MaxInt64, false, false},
				{"exact size", "", int64(len(backend.body)), false, false},
				{"exact size with whitespace", " \n", int64(len(backend.body) + 2), false, false},
				{"JSON exceeds limit", "", int64(len(backend.body) - 1), true, true},
				{"one extra whitespace byte", " ", int64(len(backend.body)), true, true},
				{"large trailing whitespace", strings.Repeat(" ", 4096), int64(len(backend.body) + 4), true, true},
				{"second JSON value exceeds limit", " {}", int64(len(backend.body) + 1), true, true},
				{"second JSON value within limit", " {}", int64(len(backend.body) + 3), true, false},
				{"invalid trailing data within limit", " junk", int64(len(backend.body) + 5), true, false},
				{"invalid trailing data exceeds limit", " junk", int64(len(backend.body) + 1), true, true},
				{"invalid trailing data unlimited", " junk", 0, true, false},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					for _, chunked := range []bool{false, true} {
						srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
							w.Write([]byte(backend.body))
							if chunked {
								w.(http.Flusher).Flush()
							}
							w.Write([]byte(tt.trailing))
						}))
						c := NewClient(WithHTTPClient(srv.Client()), WithMaxResponseBytes(tt.limit))
						c.BaseURL, c.CKANBaseURL, c.CKANDumpBaseURL, c.OpenDataBaseURL = srv.URL, srv.URL, srv.URL, srv.URL
						_, err := backend.get(context.Background(), c)
						srv.Close()
						if (err != nil) != tt.wantErr || errors.Is(err, ErrResponseTooLarge) != tt.tooLarge {
							t.Errorf("chunked=%t: error = %v, want error=%t too large=%t", chunked, err, tt.wantErr, tt.tooLarge)
						}
					}
				})
			}
			t.Run("truncated HTTP body after JSON", func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Length", strconv.Itoa(len(backend.body)+1))
					w.Write([]byte(backend.body))
				}))
				defer srv.Close()
				c := NewClient(WithHTTPClient(srv.Client()), WithMaxResponseBytes(1024))
				c.BaseURL, c.CKANBaseURL, c.CKANDumpBaseURL, c.OpenDataBaseURL = srv.URL, srv.URL, srv.URL, srv.URL
				_, err := backend.get(context.Background(), c)
				if !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Errorf("error = %v, want io.ErrUnexpectedEOF", err)
				}
			})
		})
	}
}
