package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// UlasimNoktasi represents a point of interest.
type UlasimNoktasi struct {
	core.DefaultOnemliYer
}

// TrenEndpoint contains API methods.
type TrenEndpoint struct {
	Client *client.Client
}

// NewTrenEndpoint creates a new TrenEndpoint.
func NewTrenEndpoint(client *client.Client) *TrenEndpoint {
	return &TrenEndpoint{Client: client}
}

// GetTrenGarlariList fetches data from ibb/cbs/trengarlari.
func (e *TrenEndpoint) GetTrenGarlariList(ctx context.Context) (*core.OnemliYerWrapper[UlasimNoktasi], error) {
	return client.Get[*core.OnemliYerWrapper[UlasimNoktasi]](ctx, e.Client, "ibb/cbs/trengarlari")
}

// GetHavaalaniList fetches data from ibb/cbs/havaalani.
func (e *TrenEndpoint) GetHavaalaniList(ctx context.Context) (*core.OnemliYerWrapper[UlasimNoktasi], error) {
	return client.Get[*core.OnemliYerWrapper[UlasimNoktasi]](ctx, e.Client, "ibb/cbs/havaalani")
}

// GetOtobusTerminalleriList fetches data from ibb/cbs/otobusterminalleri.
func (e *TrenEndpoint) GetOtobusTerminalleriList(ctx context.Context) (*core.OnemliYerWrapper[UlasimNoktasi], error) {
	return client.Get[*core.OnemliYerWrapper[UlasimNoktasi]](ctx, e.Client, "ibb/cbs/otobusterminalleri")
}

// GetAracMuayeneIstasyonlariList fetches data from ibb/cbs/aracmuayeneistasyonlari.
func (e *TrenEndpoint) GetAracMuayeneIstasyonlariList(ctx context.Context) (*core.OnemliYerWrapper[UlasimNoktasi], error) {
	return client.Get[*core.OnemliYerWrapper[UlasimNoktasi]](ctx, e.Client, "ibb/cbs/aracmuayeneistasyonlari")
}
