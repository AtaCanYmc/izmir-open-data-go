package endpoints

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// TestRoutes checks that methods request the upstream paths verified against
// the live API on 2026-12-21.
func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		wantPath string
		call     func(ctx context.Context, c *client.Client) error
	}{
		{
			name:     "Otopark.GetList",
			wantPath: "/ibb/izum/otoparklar",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewOtoparkEndpoint(c).GetList(ctx)
				return err
			},
		},
		{
			name:     "Izban.GetHareketSaatleri",
			wantPath: "/izban/sefersaatleri/1/2",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewIzbanEndpoint(c).GetHareketSaatleri(ctx, 1, 2)
				return err
			},
		},
		{
			name:     "Izban.GetTarife httMi=0",
			wantPath: "/izban/tutarhesaplama/1/2/0/false",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewIzbanEndpoint(c).GetTarife(ctx, 1, 2, 0, 0)
				return err
			},
		},
		{
			name:     "Izban.GetTarife httMi=1",
			wantPath: "/izban/tutarhesaplama/1/30/1/true",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewIzbanEndpoint(c).GetTarife(ctx, 1, 30, 1, 1)
				return err
			},
		},
		{
			name:     "Itfaiye.GetGruplar",
			wantPath: "/ibb/cbs/itfaiyegruplari",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewItfaiyeEndpoint(c).GetGruplar(ctx)
				return err
			},
		},
		{
			name:     "TuruncuCember.GetIsletmeler",
			wantPath: "/ibb/turuncucember/isletmeler",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewTuruncuCemberEndpoint(c).GetIsletmeler(ctx)
				return err
			},
		},
		{
			name:     "TuruncuCember.GetIsletme",
			wantPath: "/ibb/turuncucember/isletme/3",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewTuruncuCemberEndpoint(c).GetIsletme(ctx, 3)
				return err
			},
		},
		{
			name:     "TuruncuCember.GetSayilar",
			wantPath: "/ibb/turuncucember/sayilar",
			call: func(ctx context.Context, c *client.Client) error {
				_, err := NewTuruncuCemberEndpoint(c).GetSayilar(ctx)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				// null decodes into every return type, so only the path is under test.
				w.Write([]byte(`null`))
			}))
			defer srv.Close()

			c := client.NewClient(client.WithHTTPClient(srv.Client()))
			c.BaseURL = srv.URL + "/"

			if err := tt.call(context.Background(), c); err != nil {
				t.Fatalf("call: %v", err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}
		})
	}
}
