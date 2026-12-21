package core

// GeoJSONPoint represents an RFC 7946 Point geometry with [longitude, latitude] coordinates.
type GeoJSONPoint struct {
	Type        string     `json:"type"`
	Coordinates [2]float64 `json:"coordinates"`
}

// GeoJSONFeature represents an RFC 7946 Feature with a Point geometry.
type GeoJSONFeature struct {
	Type       string         `json:"type"`
	Geometry   GeoJSONPoint   `json:"geometry"`
	Properties map[string]any `json:"properties"`
}

// GeoJSONFeatureCollection represents an RFC 7946 FeatureCollection.
type GeoJSONFeatureCollection struct {
	Type     string           `json:"type"`
	Features []GeoJSONFeature `json:"features"`
}

// NewGeoJSONPointFeature builds a Point Feature from latitude (enlem) and
// longitude (boylam), storing coordinates in RFC 7946 [lon, lat] order.
func NewGeoJSONPointFeature(lat, lon float64, props map[string]any) GeoJSONFeature {
	if props == nil {
		props = map[string]any{}
	}
	return GeoJSONFeature{
		Type: "Feature",
		Geometry: GeoJSONPoint{
			Type:        "Point",
			Coordinates: [2]float64{lon, lat},
		},
		Properties: props,
	}
}

// NewGeoJSONFeatureCollection wraps features in a FeatureCollection.
func NewGeoJSONFeatureCollection(features ...GeoJSONFeature) GeoJSONFeatureCollection {
	if features == nil {
		features = []GeoJSONFeature{}
	}
	return GeoJSONFeatureCollection{
		Type:     "FeatureCollection",
		Features: features,
	}
}
