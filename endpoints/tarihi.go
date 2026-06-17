package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// TarihiYapi represents a point of interest.
type TarihiYapi struct {
	core.DefaultOnemliYer
}

// TarihiEndpoint contains API methods.
type TarihiEndpoint struct {
	Client *client.Client
}

// NewTarihiEndpoint creates a new TarihiEndpoint.
func NewTarihiEndpoint(client *client.Client) *TarihiEndpoint {
	return &TarihiEndpoint{Client: client}
}

// GetAntikKentlerList fetches data from ibb/cbs/antikkentler.
func (e *TarihiEndpoint) GetAntikKentlerList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/antikkentler")
}

// GetAntikKentYapilariList fetches data from ibb/cbs/antikkentyapilari.
func (e *TarihiEndpoint) GetAntikKentYapilariList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/antikkentyapilari")
}

// GetKoskVeKonaklarList fetches data from ibb/cbs/koskvekonaklar.
func (e *TarihiEndpoint) GetKoskVeKonaklarList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/koskvekonaklar")
}

// GetKuleAnitHeykellerList fetches data from ibb/cbs/kuleanitveheykeller.
func (e *TarihiEndpoint) GetKuleAnitHeykellerList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/kuleanitveheykeller")
}

// GetTarihiCarsiHanlarList fetches data from ibb/cbs/tarihicarsivehanlar.
func (e *TarihiEndpoint) GetTarihiCarsiHanlarList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/tarihicarsivehanlar")
}

// GetTarihiSuYapilariList fetches data from ibb/cbs/tarihisuyapilari.
func (e *TarihiEndpoint) GetTarihiSuYapilariList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/tarihisuyapilari")
}

// GetTarihiYapilarList fetches data from ibb/cbs/tarihiyapilar.
func (e *TarihiEndpoint) GetTarihiYapilarList(ctx context.Context) (*core.OnemliYerWrapper[TarihiYapi], error) {
	return client.Get[*core.OnemliYerWrapper[TarihiYapi]](ctx, e.Client, "ibb/cbs/tarihiyapilar")
}
