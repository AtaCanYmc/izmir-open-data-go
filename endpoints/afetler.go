package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// AfetToplanmaAlanlari represents a point of interest.
type AfetToplanmaAlanlari struct {
	core.DefaultOnemliYer
}

// AfetlerEndpoint contains API methods.
type AfetlerEndpoint struct {
	Client *client.Client
}

// NewAfetlerEndpoint creates a new AfetlerEndpoint.
func NewAfetlerEndpoint(client *client.Client) *AfetlerEndpoint {
	return &AfetlerEndpoint{Client: client}
}

// GetAcilDurumToplanmaAlanlari fetches data from ibb/cbs/afetaciltoplanmaalani.
func (e *AfetlerEndpoint) GetAcilDurumToplanmaAlanlari(ctx context.Context) (*core.OnemliYerWrapper[AfetToplanmaAlanlari], error) {
	return client.Get[*core.OnemliYerWrapper[AfetToplanmaAlanlari]](ctx, e.Client, "ibb/cbs/afetaciltoplanmaalani")
}
