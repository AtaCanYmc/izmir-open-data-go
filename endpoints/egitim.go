package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// EgitimKurumu represents a point of interest.
type EgitimKurumu struct {
	core.DefaultOnemliYer
}

// EgitimEndpoint contains API methods.
type EgitimEndpoint struct {
	Client *client.Client
}

// NewEgitimEndpoint creates a new EgitimEndpoint.
func NewEgitimEndpoint(client *client.Client) *EgitimEndpoint {
	return &EgitimEndpoint{Client: client}
}

// GetEngelliOkullariList fetches data from ibb/cbs/engelliokullari.
func (e *EgitimEndpoint) GetEngelliOkullariList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/engelliokullari")
}

// GetAnaokullarList fetches data from ibb/cbs/anaokullari.
func (e *EgitimEndpoint) GetAnaokullarList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/anaokullari")
}

// GetEtutMerkezleriList fetches data from ibb/cbs/etutmerkezleri.
func (e *EgitimEndpoint) GetEtutMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/etutmerkezleri")
}

// GetHalkEgitimList fetches data from ibb/cbs/halkegitim.
func (e *EgitimEndpoint) GetHalkEgitimList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/halkegitim")
}

// GetIlkokullarList fetches data from ibb/cbs/ilkokullar.
func (e *EgitimEndpoint) GetIlkokullarList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/ilkokullar")
}

// GetKolejlerList fetches data from ibb/cbs/kolejler.
func (e *EgitimEndpoint) GetKolejlerList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/kolejler")
}

// GetLiselerList fetches data from ibb/cbs/liseler.
func (e *EgitimEndpoint) GetLiselerList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/liseler")
}

// GetMeslekLiseleriList fetches data from ibb/cbs/meslekliseleri.
func (e *EgitimEndpoint) GetMeslekLiseleriList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/meslekliseleri")
}

// GetOrtaokullarList fetches data from ibb/cbs/ortaokullar.
func (e *EgitimEndpoint) GetOrtaokullarList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/ortaokullar")
}

// GetSanatOkullariList fetches data from ibb/cbs/sanatokullari.
func (e *EgitimEndpoint) GetSanatOkullariList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/sanatokullari")
}

// GetUniversitelerList fetches data from ibb/cbs/universiteler.
func (e *EgitimEndpoint) GetUniversitelerList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/universiteler")
}

// GetMilliEgitimList fetches data from ibb/cbs/milliegitim.
func (e *EgitimEndpoint) GetMilliEgitimList(ctx context.Context) (*core.OnemliYerWrapper[EgitimKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[EgitimKurumu]](ctx, e.Client, "ibb/cbs/milliegitim")
}
