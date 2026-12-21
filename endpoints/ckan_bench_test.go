package endpoints

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

type benchCKANClient struct {
	pages map[int][]byte
}

func (bc benchCKANClient) Do(req *http.Request) (*http.Response, error) {
	offset, _ := strconv.Atoi(req.URL.Query().Get("offset"))
	body := bc.pages[offset]
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
		Request:    req,
	}, nil
}

func BenchmarkAllDatastoreRecords(b *testing.B) {
	const total = 1000
	const pageSize = 100
	type rec struct {
		ID   int    `json:"_id"`
		Name string `json:"name"`
	}

	pages := make(map[int][]byte, total/pageSize)
	for offset := 0; offset < total; offset += pageSize {
		records := make([]rec, pageSize)
		for i := range records {
			records[i] = rec{ID: offset + i + 1, Name: "Konak"}
		}
		env := map[string]any{
			"success": true,
			"result": map[string]any{
				"resource_id": "bench-res",
				"records":     records,
				"limit":       pageSize,
				"offset":      offset,
				"total":       total,
			},
		}
		raw, err := json.Marshal(env)
		if err != nil {
			b.Fatal(err)
		}
		pages[offset] = raw
	}

	c := client.NewClient(client.WithHTTPClient(benchCKANClient{pages: pages}))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		count := 0
		for _, err := range AllDatastoreRecords[rec](context.Background(), c, "bench-res", CKANDatastoreSearchOptions{Limit: pageSize}) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != total {
			b.Fatalf("count = %d, want %d", count, total)
		}
	}
}
