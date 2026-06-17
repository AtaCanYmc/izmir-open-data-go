package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// SaglikKurumu represents a point of interest.
type SaglikKurumu struct {
	core.DefaultOnemliYer
}

// SaglikEndpoint contains API methods.
type SaglikEndpoint struct {
	Client *client.Client
}

// NewSaglikEndpoint creates a new SaglikEndpoint.
func NewSaglikEndpoint(client *client.Client) *SaglikEndpoint {
	return &SaglikEndpoint{Client: client}
}

// GetAcilYardimIstasyonlariList fetches data from ibb/cbs/acilyardimistasyonu.
func (e *SaglikEndpoint) GetAcilYardimIstasyonlariList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/acilyardimistasyonu")
}

// GetAileSagligiMerkezleriList fetches data from ibb/cbs/ailesagligimerkezleri.
func (e *SaglikEndpoint) GetAileSagligiMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/ailesagligimerkezleri")
}

// GetAgizDisSagligiMerkezleriList fetches data from ibb/cbs/agizvedissagligimerkezleri.
func (e *SaglikEndpoint) GetAgizDisSagligiMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/agizvedissagligimerkezleri")
}

// GetAnaCocukSagligiMerkezleriList fetches data from ibb/cbs/anacocuksagligimerkezleri.
func (e *SaglikEndpoint) GetAnaCocukSagligiMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/anacocuksagligimerkezleri")
}

// GetDalMerkezleriList fetches data from ibb/cbs/dalmerkezleri.
func (e *SaglikEndpoint) GetDalMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/dalmerkezleri")
}

// GetHastanelerList fetches data from ibb/cbs/hastaneler.
func (e *SaglikEndpoint) GetHastanelerList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/hastaneler")
}

// GetKanMerkezleriList fetches data from ibb/cbs/kanmerkezleri.
func (e *SaglikEndpoint) GetKanMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/kanmerkezleri")
}

// GetLaboratuvarlarList fetches data from ibb/cbs/laboratuvarlar.
func (e *SaglikEndpoint) GetLaboratuvarlarList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/laboratuvarlar")
}

// GetPolikliniklerList fetches data from ibb/cbs/poliklinikler.
func (e *SaglikEndpoint) GetPolikliniklerList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/poliklinikler")
}

// GetTipMerkezleriList fetches data from ibb/cbs/tipmerkezleri.
func (e *SaglikEndpoint) GetTipMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/tipmerkezleri")
}

// GetToplumSagligiMerkezleriList fetches data from ibb/cbs/toplumsagligimerkezleri.
func (e *SaglikEndpoint) GetToplumSagligiMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/toplumsagligimerkezleri")
}

// GetVeremSavasDispanserleriList fetches data from ibb/cbs/veremsavasdispanserleri.
func (e *SaglikEndpoint) GetVeremSavasDispanserleriList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/veremsavasdispanserleri")
}

// GetVeterinerliklerList fetches data from ibb/cbs/veterinerlikler.
func (e *SaglikEndpoint) GetVeterinerliklerList(ctx context.Context) (*core.OnemliYerWrapper[SaglikKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[SaglikKurumu]](ctx, e.Client, "ibb/cbs/veterinerlikler")
}
