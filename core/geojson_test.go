package core

import (
	"encoding/json"
	"testing"
)

func TestGeoJSONFeatureCollection(t *testing.T) {
	f := NewGeoJSONPointFeature(38.4237, 27.1428, map[string]any{"name": "Konak"})
	fc := NewGeoJSONFeatureCollection(f)

	b, err := json.Marshal(fc)
	if err != nil {
		t.Fatal(err)
	}
	var decoded GeoJSONFeatureCollection
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Type != "FeatureCollection" || len(decoded.Features) != 1 {
		t.Fatalf("unexpected decoded: %+v", decoded)
	}
	coords := decoded.Features[0].Geometry.Coordinates
	if coords[0] != 27.1428 || coords[1] != 38.4237 {
		t.Fatalf("coords = %v, want [27.1428 38.4237] (lon, lat)", coords)
	}
}
