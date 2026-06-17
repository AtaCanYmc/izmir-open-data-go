package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// Muhtarlik represents a point of interest.
type Muhtarlik struct {
	core.DefaultOnemliYer
}

// MuhtarliklarEndpoint contains API methods.
type MuhtarliklarEndpoint struct {
	Client *client.Client
}

// NewMuhtarliklarEndpoint creates a new MuhtarliklarEndpoint.
func NewMuhtarliklarEndpoint(client *client.Client) *MuhtarliklarEndpoint {
	return &MuhtarliklarEndpoint{Client: client}
}

// GetList fetches data from ibb/cbs/muhtarliklar.
func (e *MuhtarliklarEndpoint) GetList(ctx context.Context) (*core.OnemliYerWrapper[Muhtarlik], error) {
	return client.Get[*core.OnemliYerWrapper[Muhtarlik]](ctx, e.Client, "ibb/cbs/muhtarliklar")
}
