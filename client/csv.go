package client

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"strings"
)

// StreamCSV fetches a CSV file and yields its data rows one at a time, keyed
// by the header row, without holding the whole file in memory. The response
// body stays open until the loop ends.
//
// Headers and values are trimmed of spaces and stray quotes, and a UTF-8
// byte order mark before the first header is dropped. A row shorter than the
// header gets "" for the missing columns; extra fields are ignored. The first
// error, from the request or from parsing, is yielded once and ends the loop.
func StreamCSV(ctx context.Context, c *Client, reqURL string, delimiter rune) iter.Seq2[map[string]string, error] {
	return func(yield func(map[string]string, error) bool) {
		resp, err := c.do(ctx, reqURL, false)
		if err != nil {
			yield(nil, err)
			return
		}
		defer resp.Body.Close()

		r := csv.NewReader(resp.Body)
		r.Comma = delimiter
		r.LazyQuotes = true
		r.FieldsPerRecord = -1
		r.ReuseRecord = true

		header, err := r.Read()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			yield(nil, fmt.Errorf("failed to parse CSV: %w", err))
			return
		}
		headers := make([]string, len(header))
		for i, h := range header {
			if i == 0 {
				h = strings.TrimPrefix(h, "\uFEFF")
			}
			headers[i] = cleanCSVField(h)
		}

		for {
			rec, err := r.Read()
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				yield(nil, fmt.Errorf("failed to parse CSV: %w", err))
				return
			}
			row := make(map[string]string, len(headers))
			for i, h := range headers {
				if i < len(rec) {
					row[h] = cleanCSVField(rec[i])
				} else {
					row[h] = ""
				}
			}
			if !yield(row, nil) {
				return
			}
		}
	}
}

// GetCSV fetches a whole CSV file with the rules of StreamCSV and returns its
// data rows keyed by the header row.
func GetCSV(ctx context.Context, c *Client, reqURL string, delimiter rune) ([]map[string]string, error) {
	var rows []map[string]string
	for row, err := range StreamCSV(ctx, c, reqURL, delimiter) {
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func cleanCSVField(s string) string {
	return strings.Trim(strings.TrimSpace(s), "\"")
}
