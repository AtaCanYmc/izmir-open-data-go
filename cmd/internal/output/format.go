package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// Format controls CLI output serialization.
type Format string

const (
	FormatTable    Format = "table"
	FormatJSON     Format = "json"
	FormatNDJSON   Format = "ndjson"
	FormatCSV      Format = "csv"
	FormatMarkdown Format = "markdown"
	FormatGeoJSON  Format = "geojson"
)

// ParseFormat validates a format flag string.
func ParseFormat(s string) (Format, error) {
	switch Format(strings.ToLower(strings.TrimSpace(s))) {
	case "", FormatTable:
		return FormatTable, nil
	case FormatJSON:
		return FormatJSON, nil
	case FormatNDJSON:
		return FormatNDJSON, nil
	case FormatCSV:
		return FormatCSV, nil
	case FormatMarkdown, "md":
		return FormatMarkdown, nil
	case FormatGeoJSON:
		return FormatGeoJSON, nil
	default:
		return "", fmt.Errorf("unsupported format %q (valid: table, json, ndjson, csv, markdown, geojson)", s)
	}
}

// Write serializes v to w in the requested format.
func Write(w io.Writer, format Format, v any) error {
	switch format {
	case FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	case FormatNDJSON:
		return writeNDJSON(w, v)
	case FormatCSV:
		return writeTabular(w, v, FormatCSV)
	case FormatTable:
		return writeTabular(w, v, FormatTable)
	case FormatMarkdown:
		return writeTabular(w, v, FormatMarkdown)
	case FormatGeoJSON:
		return writeGeoJSON(w, v)
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

// FilterAndProject applies optional --where (key=value) and --select (col1,col2)
// filters to a JSON-serializable slice or object.
func FilterAndProject(v any, where, selectCols string) (any, error) {
	if strings.TrimSpace(where) == "" && strings.TrimSpace(selectCols) == "" {
		return v, nil
	}
	norm, err := toNormalized(v)
	if err != nil {
		return nil, err
	}
	rows, isSlice := norm.([]any)
	if !isSlice {
		rows = []any{norm}
	}

	var filterKey, filterVal string
	if w := strings.TrimSpace(where); w != "" {
		k, val, ok := strings.Cut(w, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("invalid --where %q (expected key=value)", where)
		}
		filterKey = strings.TrimSpace(k)
		filterVal = strings.ToLower(strings.TrimSpace(val))
	}

	var cols []string
	if s := strings.TrimSpace(selectCols); s != "" {
		for _, c := range strings.Split(s, ",") {
			if c = strings.TrimSpace(c); c != "" {
				cols = append(cols, c)
			}
		}
	}

	out := make([]any, 0, len(rows))
	for _, item := range rows {
		m, ok := item.(map[string]any)
		if !ok {
			if filterKey == "" {
				out = append(out, item)
			}
			continue
		}
		if filterKey != "" {
			got := strings.ToLower(cellString(m[filterKey]))
			if got != filterVal {
				continue
			}
		}
		if len(cols) > 0 {
			proj := make(map[string]any, len(cols))
			for _, c := range cols {
				if val, exists := m[c]; exists {
					proj[c] = val
				}
			}
			out = append(out, proj)
		} else {
			out = append(out, m)
		}
	}

	if !isSlice {
		if len(out) == 0 {
			return map[string]any{}, nil
		}
		return out[0], nil
	}
	return out, nil
}

func toNormalized(v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func writeNDJSON(w io.Writer, v any) error {
	norm, err := toNormalized(v)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	if rows, ok := norm.([]any); ok {
		for _, row := range rows {
			if err := enc.Encode(row); err != nil {
				return err
			}
		}
		return nil
	}
	return enc.Encode(norm)
}

func writeTabular(w io.Writer, v any, mode Format) error {
	norm, err := toNormalized(v)
	if err != nil {
		return err
	}
	var rows []map[string]any
	switch t := norm.(type) {
	case []any:
		for _, item := range t {
			if m, ok := item.(map[string]any); ok {
				rows = append(rows, m)
			} else {
				rows = append(rows, map[string]any{"value": item})
			}
		}
	case map[string]any:
		rows = []map[string]any{t}
	default:
		rows = []map[string]any{{"value": t}}
	}

	if len(rows) == 0 {
		return nil
	}

	colSet := make(map[string]struct{})
	for _, r := range rows {
		for k := range r {
			colSet[k] = struct{}{}
		}
	}
	cols := make([]string, 0, len(colSet))
	for k := range colSet {
		cols = append(cols, k)
	}
	sort.Strings(cols)

	switch mode {
	case FormatCSV:
		cw := csv.NewWriter(w)
		if err := cw.Write(cols); err != nil {
			return err
		}
		for _, r := range rows {
			rec := make([]string, len(cols))
			for i, c := range cols {
				rec[i] = cellString(r[c])
			}
			if err := cw.Write(rec); err != nil {
				return err
			}
		}
		cw.Flush()
		return cw.Error()
	case FormatMarkdown:
		fmt.Fprintf(w, "| %s |\n", strings.Join(cols, " | "))
		sep := make([]string, len(cols))
		for i := range sep {
			sep[i] = "---"
		}
		fmt.Fprintf(w, "| %s |\n", strings.Join(sep, " | "))
		for _, r := range rows {
			rec := make([]string, len(cols))
			for i, c := range cols {
				rec[i] = strings.ReplaceAll(cellString(r[c]), "|", "\\|")
			}
			fmt.Fprintf(w, "| %s |\n", strings.Join(rec, " | "))
		}
		return nil
	default:
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, strings.Join(cols, "\t"))
		for _, r := range rows {
			rec := make([]string, len(cols))
			for i, c := range cols {
				rec[i] = cellString(r[c])
			}
			fmt.Fprintln(tw, strings.Join(rec, "\t"))
		}
		return tw.Flush()
	}
}

func writeGeoJSON(w io.Writer, v any) error {
	norm, err := toNormalized(v)
	if err != nil {
		return err
	}
	var items []any
	switch t := norm.(type) {
	case []any:
		items = t
	case map[string]any:
		if k, ok := t["kayitlar"].([]any); ok {
			items = k
		} else if k, ok := t["onemliyer"].([]any); ok {
			items = k
		} else {
			items = []any{t}
		}
	}

	features := make([]core.GeoJSONFeature, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		lat, okLat := extractCoord(m, "enlem", "ENLEM", "Enlem", "lat", "latitude", "KoorY")
		lon, okLon := extractCoord(m, "boylam", "BOYLAM", "Boylam", "lon", "lng", "longitude", "KoorX")
		if !okLat || !okLon {
			continue
		}
		features = append(features, core.NewGeoJSONPointFeature(lat, lon, m))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(core.NewGeoJSONFeatureCollection(features...))
}

func extractCoord(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch n := v.(type) {
		case float64:
			return n, true
		case string:
			f, err := strconv.ParseFloat(strings.TrimSpace(strings.ReplaceAll(n, ",", ".")), 64)
			if err == nil {
				return f, true
			}
		}
	}
	return 0, false
}

func cellString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%g", t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}
