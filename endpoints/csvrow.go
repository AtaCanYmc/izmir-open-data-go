package endpoints

import (
	"context"
	"fmt"
	"iter"
	"strconv"
	"strings"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// csvRow reads typed columns from one CSV record and keeps the first error,
// so a malformed value or a column missing from the header fails the call
// instead of becoming zero. A missing column usually means the source changed
// its delimiter.
type csvRow struct {
	rec  map[string]string
	line int // 1-based data row, for error messages
	err  error
}

func (r *csvRow) str(col string) string {
	v, ok := r.rec[col]
	if !ok && r.err == nil {
		r.err = fmt.Errorf("csv row %d: column %s missing from header", r.line, col)
	}
	return v
}

func (r *csvRow) int(col string) int {
	v := r.str(col)
	n, err := strconv.Atoi(v)
	if err != nil {
		r.fail(col, v)
	}
	return n
}

func (r *csvRow) float(col string) float64 {
	v := r.str(col)
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		r.fail(col, v)
	}
	return f
}

// bool reads "True"/"False" in any case.
func (r *csvRow) bool(col string) bool {
	v := r.str(col)
	b, err := strconv.ParseBool(strings.ToLower(v))
	if err != nil {
		r.fail(col, v)
	}
	return b
}

func (r *csvRow) fail(col, v string) {
	if r.err == nil {
		r.err = fmt.Errorf("csv row %d: column %s: invalid value %q", r.line, col, v)
	}
}

// streamCSV fetches a CSV file and yields each row converted with fn. The
// first request, parse or conversion error is yielded once and ends the loop.
func streamCSV[T any](ctx context.Context, c *client.Client, url string, delimiter rune, fn func(*csvRow) T) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		line := 0
		for rec, err := range client.StreamCSV(ctx, c, url, delimiter) {
			if err != nil {
				yield(zero, err)
				return
			}
			line++
			row := &csvRow{rec: rec, line: line}
			v := fn(row)
			if row.err != nil {
				yield(zero, row.err)
				return
			}
			if !yield(v, nil) {
				return
			}
		}
	}
}

// fetchCSV is streamCSV collected into a slice.
func fetchCSV[T any](ctx context.Context, c *client.Client, url string, delimiter rune, fn func(*csvRow) T) ([]T, error) {
	var out []T
	for v, err := range streamCSV(ctx, c, url, delimiter, fn) {
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
