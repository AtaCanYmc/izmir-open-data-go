package client

import "testing"

func TestPathSegment(t *testing.T) {
	tests := []struct {
		in, want string
		wantErr  bool
	}{
		{"2026-12-21", "2026-12-21", false},
		{"Konak", "Konak", false},
		{"Karşıyaka", "Kar%C5%9F%C4%B1yaka", false},
		{"a/b", "a%2Fb", false},
		{"x?y=1", "x%3Fy=1", false},
		{"x#frag", "x%23frag", false},
		{"a b", "a%20b", false},
		{"", "", true},
		{".", "", true},
		{"..", "", true},
	}
	for _, tt := range tests {
		got, err := PathSegment(tt.in)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("PathSegment(%q) = %q, %v; want %q, err %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}
