package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// CografiYer represents a geographical location.
type CografiYer struct {
	core.DefaultOnemliYer
}

// CografiEndpoint contains geographically related API methods.
type CografiEndpoint struct {
	Client *client.Client
}

// NewCografiEndpoint creates a new CografiEndpoint.
func NewCografiEndpoint(client *client.Client) *CografiEndpoint {
	return &CografiEndpoint{Client: client}
}

// GetAdaYarimadaList fetches island and peninsula locations.
func (e *CografiEndpoint) GetAdaYarimadaList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/adayarimada")
}

// GetBurunlarList fetches cape locations.
func (e *CografiEndpoint) GetBurunlarList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/burunlar")
}

// GetDagTepeList fetches mountain and hill locations.
func (e *CografiEndpoint) GetDagTepeList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/dagtepe")
}

// GetGollerList fetches lake locations.
func (e *CografiEndpoint) GetGollerList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/goller")
}

// GetKorfezKoylarList fetches gulf and bay locations.
func (e *CografiEndpoint) GetKorfezKoylarList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/korfezvekoylar")
}

// GetNehirCaylarList fetches river and stream locations.
func (e *CografiEndpoint) GetNehirCaylarList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/nehirvecaylar")
}

// GetOrmanlarList fetches forest locations.
func (e *CografiEndpoint) GetOrmanlarList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/ormanlar")
}

// GetMeydanlarList fetches square locations.
func (e *CografiEndpoint) GetMeydanlarList(ctx context.Context) (*core.OnemliYerWrapper[CografiYer], error) {
	return client.Get[*core.OnemliYerWrapper[CografiYer]](ctx, e.Client, "ibb/cbs/meydanlar")
}
