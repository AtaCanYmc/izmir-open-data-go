package endpoints

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// TestPathSegmentsEscaped checks that string arguments cannot change the
// route or inject a query string.
func TestPathSegmentsEscaped(t *testing.T) {
	tests := []struct {
		name    string
		wantRaw string
		call    func(ctx context.Context, c *client.Client) error
	}{
		{
			name:    "Iklim date with query",
			wantRaw: "/ibb/cevre/havadegerleri/2026-12-21%3Fx=1",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewIklimEndpoint(c).GetGunlukHavaKalitesiOlcumleri(ctx, "2026-12-21?x=1")
				return err
			},
		},
		{
			name:    "Pazarlar date with slash",
			wantRaw: "/ibb/halfiyatlari/balik/..%2Fsebzemeyve",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewPazarlarEndpoint(c).GetBalikHalFiyatlari(ctx, "../sebzemeyve")
				return err
			},
		},
		{
			name:    "Vapur pier names",
			wantRaw: "/izdeniz/vapursaatleri/Kar%C5%9F%C4%B1yaka/a%2Fb/1/0",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewVapurEndpoint(c).GetHareketSaatleri(ctx, "Karşıyaka", "a/b", 1, 0)
				return err
			},
		},
		{
			name:    "Vapur pier ID",
			wantRaw: "/izdeniz/iskelesefersaatleri/7%23x/2",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewVapurEndpoint(c).GetHareketSaatleriByHat(ctx, "7#x", 2)
				return err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotRaw, gotQuery string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotRaw, gotQuery = r.URL.EscapedPath(), r.URL.RawQuery
				w.Write([]byte(`null`))
			}))
			defer srv.Close()
			c := client.NewClient(client.WithHTTPClient(srv.Client()))
			c.BaseURL = srv.URL + "/"
			if err := tt.call(context.Background(), c); err != nil {
				t.Fatalf("call: %v", err)
			}
			if gotRaw != tt.wantRaw || gotQuery != "" {
				t.Errorf("path = %q query = %q, want %q and no query", gotRaw, gotQuery, tt.wantRaw)
			}
		})
	}

	c := client.NewClient()
	if _, err := NewIklimEndpoint(c).GetGunlukHavaKalitesiOlcumleri(context.Background(), ".."); err == nil {
		t.Error(`".." segment: want error`)
	}
	if _, err := NewVapurEndpoint(c).GetHareketSaatleriByHat(context.Background(), "", 1); err == nil {
		t.Error("empty segment: want error")
	}
}
