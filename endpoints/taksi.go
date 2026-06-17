package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// TaksiDurak represents a point of interest.
type TaksiDurak struct {
	core.DefaultOnemliYer
}

// TaksiEndpoint contains API methods.
type TaksiEndpoint struct {
	Client *client.Client
}

// NewTaksiEndpoint creates a new TaksiEndpoint.
func NewTaksiEndpoint(client *client.Client) *TaksiEndpoint {
	return &TaksiEndpoint{Client: client}
}

// GetDurakList fetches data from ibb/cbs/taksiduraklari.
func (e *TaksiEndpoint) GetDurakList(ctx context.Context) (*core.OnemliYerWrapper[TaksiDurak], error) {
	return client.Get[*core.OnemliYerWrapper[TaksiDurak]](ctx, e.Client, "ibb/cbs/taksiduraklari")
}
