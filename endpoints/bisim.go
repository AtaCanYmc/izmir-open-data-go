package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// BisimIstasyon represents a point of interest.
type BisimIstasyon struct {
	core.DefaultOnemliYer
}

// BisimEndpoint contains API methods.
type BisimEndpoint struct {
	Client *client.Client
}

// NewBisimEndpoint creates a new BisimEndpoint.
func NewBisimEndpoint(client *client.Client) *BisimEndpoint {
	return &BisimEndpoint{Client: client}
}

// GetIstasyonList fetches data from izulas/bisim/istasyonlar.
func (e *BisimEndpoint) GetIstasyonList(ctx context.Context) (*core.OnemliYerWrapper[BisimIstasyon], error) {
	return client.Get[*core.OnemliYerWrapper[BisimIstasyon]](ctx, e.Client, "izulas/bisim/istasyonlar")
}
