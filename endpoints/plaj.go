package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// Plaj represents a point of interest.
type Plaj struct {
	core.DefaultOnemliYer
}

// PlajEndpoint contains API methods.
type PlajEndpoint struct {
	Client *client.Client
}

// NewPlajEndpoint creates a new PlajEndpoint.
func NewPlajEndpoint(client *client.Client) *PlajEndpoint {
	return &PlajEndpoint{Client: client}
}

// GetPlajlarList fetches data from ibb/cbs/plajlar.
func (e *PlajEndpoint) GetPlajlarList(ctx context.Context) (*core.OnemliYerWrapper[Plaj], error) {
	return client.Get[*core.OnemliYerWrapper[Plaj]](ctx, e.Client, "ibb/cbs/plajlar")
}

// GetHamamlarList fetches data from ibb/cbs/hamamlar.
func (e *PlajEndpoint) GetHamamlarList(ctx context.Context) (*core.OnemliYerWrapper[Plaj], error) {
	return client.Get[*core.OnemliYerWrapper[Plaj]](ctx, e.Client, "ibb/cbs/hamamlar")
}

// GetKaplicalarList fetches data from ibb/cbs/kaplicalar.
func (e *PlajEndpoint) GetKaplicalarList(ctx context.Context) (*core.OnemliYerWrapper[Plaj], error) {
	return client.Get[*core.OnemliYerWrapper[Plaj]](ctx, e.Client, "ibb/cbs/kaplicalar")
}

// GetFuarList fetches data from ibb/cbs/fuar.
func (e *PlajEndpoint) GetFuarList(ctx context.Context) (*core.OnemliYerWrapper[Plaj], error) {
	return client.Get[*core.OnemliYerWrapper[Plaj]](ctx, e.Client, "ibb/cbs/fuar")
}

// GetMaviBayrakliPlajlarList fetches blue flag beaches from ibb/cbs/mavibayrakplajlar.
func (e *PlajEndpoint) GetMaviBayrakliPlajlarList(ctx context.Context) (*core.OnemliYerWrapper[Plaj], error) {
	return client.Get[*core.OnemliYerWrapper[Plaj]](ctx, e.Client, "ibb/cbs/mavibayrakplajlar")
}
