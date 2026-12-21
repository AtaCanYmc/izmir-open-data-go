package endpoints

import (
	"fmt"
	"strconv"
	"strings"
)

// csvRow reads typed columns from one CSV record and keeps the first parse
// error, so a malformed value fails the call instead of becoming zero.
type csvRow struct {
	rec  map[string]string
	line int // 1-based data row, for error messages
	err  error
}

func (r *csvRow) str(col string) string { return r.rec[col] }

func (r *csvRow) int(col string) int {
	v := strings.TrimSpace(r.rec[col])
	n, err := strconv.Atoi(v)
	if err != nil {
		r.fail(col, v)
	}
	return n
}

func (r *csvRow) float(col string) float64 {
	v := strings.TrimSpace(r.rec[col])
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		r.fail(col, v)
	}
	return f
}

// bool reads "True"/"False" in any case.
func (r *csvRow) bool(col string) bool {
	v := strings.TrimSpace(r.rec[col])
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

// mapCSV converts every record with fn, stopping at the first parse error.
func mapCSV[T any](records []map[string]string, fn func(*csvRow) T) ([]T, error) {
	out := make([]T, 0, len(records))
	for i, rec := range records {
		row := &csvRow{rec: rec, line: i + 1}
		v := fn(row)
		if row.err != nil {
			return nil, row.err
		}
		out = append(out, v)
	}
	return out, nil
}
