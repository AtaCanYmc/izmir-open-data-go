package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// WizmirNetKonum represents a point of interest.
type WizmirNetKonum struct {
	core.DefaultOnemliYer
}

// WizmirnetEndpoint contains API methods.
type WizmirnetEndpoint struct {
	Client *client.Client
}

// NewWizmirnetEndpoint creates a new WizmirnetEndpoint.
func NewWizmirnetEndpoint(client *client.Client) *WizmirnetEndpoint {
	return &WizmirnetEndpoint{Client: client}
}

// GetList fetches data from ibb/cbs/wizmirnetnoktalari.
func (e *WizmirnetEndpoint) GetList(ctx context.Context) (*core.OnemliYerWrapper[WizmirNetKonum], error) {
	return client.Get[*core.OnemliYerWrapper[WizmirNetKonum]](ctx, e.Client, "ibb/cbs/wizmirnetnoktalari")
}
