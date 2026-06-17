package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// HizmetNoktasi represents a point of interest.
type HizmetNoktasi struct {
	core.DefaultOnemliYer
}

// HizmetEndpoint contains API methods.
type HizmetEndpoint struct {
	Client *client.Client
}

// NewHizmetEndpoint creates a new HizmetEndpoint.
func NewHizmetEndpoint(client *client.Client) *HizmetEndpoint {
	return &HizmetEndpoint{Client: client}
}

// GetHizmetNoktaList fetches data from ibb/cbs/izbbhizmetnoktalari.
func (e *HizmetEndpoint) GetHizmetNoktaList(ctx context.Context) (*core.OnemliYerWrapper[HizmetNoktasi], error) {
	return client.Get[*core.OnemliYerWrapper[HizmetNoktasi]](ctx, e.Client, "ibb/cbs/izbbhizmetnoktalari")
}
