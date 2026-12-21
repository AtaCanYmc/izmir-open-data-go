package client

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type staticBodyClient struct {
	body []byte
}

func (s staticBodyClient) Do(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/csv; charset=utf-8"}},
		Body:       io.NopCloser(bytes.NewReader(s.body)),
		Request:    req,
	}, nil
}

func FuzzParseRetryAfter(f *testing.F) {
	f.Add("")
	f.Add("0")
	f.Add("120")
	f.Add("-5")
	f.Add("Mon, 21 Dec 2026 12:00:30 GMT")
	f.Add("invalid")

	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, input string) {
		d := parseRetryAfter(input, now)
		if d < 0 {
			t.Fatalf("parseRetryAfter(%q) = %v, want >= 0", input, d)
		}
	})
}

func FuzzStreamCSV(f *testing.F) {
	f.Add([]byte("A;B;C\n1;2;3\n4;5\n"), true)
	f.Add([]byte("\xef\xbb\xbf\"A\",\"B\"\n\"x\",\"y\"\n"), false)
	f.Add([]byte(""), true)

	f.Fuzz(func(t *testing.T, data []byte, useSemicolon bool) {
		delim := ','
		if useSemicolon {
			delim = ';'
		}
		c := NewClient(WithHTTPClient(staticBodyClient{body: data}), WithMaxResponseBytes(1<<20))
		for _, err := range StreamCSV(context.Background(), c, "https://example.invalid/f.csv", delim) {
			if err != nil {
				break
			}
		}
	})
}

func makeBenchmarkCSV(rows int) []byte {
	var sb strings.Builder
	sb.WriteString("HAT_NO;YON;BOYLAM;ENLEM\n")
	for i := 0; i < rows; i++ {
		sb.WriteString("104;1;27.1428;38.4237\n")
	}
	return []byte(sb.String())
}

func BenchmarkStreamCSV(b *testing.B) {
	payload := makeBenchmarkCSV(10_000)
	c := NewClient(WithHTTPClient(staticBodyClient{body: payload}))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		count := 0
		for _, err := range StreamCSV(context.Background(), c, "https://example.invalid/bench.csv", ';') {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 10_000 {
			b.Fatalf("count = %d, want 10000", count)
		}
	}
}

func BenchmarkGetCSV(b *testing.B) {
	payload := makeBenchmarkCSV(10_000)
	c := NewClient(WithHTTPClient(staticBodyClient{body: payload}))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		rows, err := GetCSV(context.Background(), c, "https://example.invalid/bench.csv", ';')
		if err != nil {
			b.Fatal(err)
		}
		if len(rows) != 10_000 {
			b.Fatalf("len = %d, want 10000", len(rows))
		}
	}
}
