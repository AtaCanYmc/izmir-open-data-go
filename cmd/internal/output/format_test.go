package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseFormat(t *testing.T) {
	for _, f := range []string{"", "table", "json", "ndjson", "csv", "JSON"} {
		if _, err := ParseFormat(f); err != nil {
			t.Errorf("ParseFormat(%q) unexpected error: %v", f, err)
		}
	}
	if _, err := ParseFormat("xml"); err == nil {
		t.Error("expected error for unsupported format xml")
	}
}

func TestWriteFormats(t *testing.T) {
	rows := []map[string]any{
		{"id": 1, "name": "Konak"},
		{"id": 2, "name": "Bornova"},
	}

	var buf bytes.Buffer
	if err := Write(&buf, FormatJSON, rows); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"Konak"`) {
		t.Fatalf("json output = %q", buf.String())
	}

	buf.Reset()
	if err := Write(&buf, FormatNDJSON, rows); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("ndjson lines = %d, want 2", len(lines))
	}

	buf.Reset()
	if err := Write(&buf, FormatCSV, rows); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buf.String(), "id,name\n1,Konak\n2,Bornova\n") {
		t.Fatalf("csv output = %q", buf.String())
	}

	buf.Reset()
	if err := Write(&buf, FormatTable, rows); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "id") || !strings.Contains(buf.String(), "Bornova") {
		t.Fatalf("table output = %q", buf.String())
	}

	buf.Reset()
	if err := Write(&buf, FormatMarkdown, rows); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "| id | name |") || !strings.Contains(buf.String(), "| 1 | Konak |") {
		t.Fatalf("markdown output = %q", buf.String())
	}

	geoRows := []map[string]any{{"name": "Konak", "enlem": 38.4237, "boylam": 27.1428}}
	buf.Reset()
	if err := Write(&buf, FormatGeoJSON, geoRows); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"FeatureCollection"`) || !strings.Contains(buf.String(), "27.1428") {
		t.Fatalf("geojson output = %q", buf.String())
	}

	filtered, err := FilterAndProject(rows, "name=Konak", "name")
	if err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := Write(&buf, FormatCSV, filtered); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "name\nKonak\n" {
		t.Fatalf("filtered csv = %q", buf.String())
	}
}
