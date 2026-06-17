package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// SosyalHizmetMerkezi represents a point of interest.
type SosyalHizmetMerkezi struct {
	core.DefaultOnemliYer
}

// SosyalEndpoint contains API methods.
type SosyalEndpoint struct {
	Client *client.Client
}

// NewSosyalEndpoint creates a new SosyalEndpoint.
func NewSosyalEndpoint(client *client.Client) *SosyalEndpoint {
	return &SosyalEndpoint{Client: client}
}

// GetAileDayanismaMerkezleriList fetches data from ibb/cbs/ailedayanismamerkezleri.
func (e *SosyalEndpoint) GetAileDayanismaMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SosyalHizmetMerkezi], error) {
	return client.Get[*core.OnemliYerWrapper[SosyalHizmetMerkezi]](ctx, e.Client, "ibb/cbs/ailedayanismamerkezleri")
}

// GetCocukGenclikMerkezleriList fetches data from ibb/cbs/cocukvegenclikmerkezleri.
func (e *SosyalEndpoint) GetCocukGenclikMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SosyalHizmetMerkezi], error) {
	return client.Get[*core.OnemliYerWrapper[SosyalHizmetMerkezi]](ctx, e.Client, "ibb/cbs/cocukvegenclikmerkezleri")
}

// GetCocukYuvalariList fetches data from ibb/cbs/cocukyuvalari.
func (e *SosyalEndpoint) GetCocukYuvalariList(ctx context.Context) (*core.OnemliYerWrapper[SosyalHizmetMerkezi], error) {
	return client.Get[*core.OnemliYerWrapper[SosyalHizmetMerkezi]](ctx, e.Client, "ibb/cbs/cocukyuvalari")
}

// GetHuzurevleriList fetches data from ibb/cbs/huzurevleri.
func (e *SosyalEndpoint) GetHuzurevleriList(ctx context.Context) (*core.OnemliYerWrapper[SosyalHizmetMerkezi], error) {
	return client.Get[*core.OnemliYerWrapper[SosyalHizmetMerkezi]](ctx, e.Client, "ibb/cbs/huzurevleri")
}

// GetToplumMerkezleriList fetches data from ibb/cbs/toplummerkezleri.
func (e *SosyalEndpoint) GetToplumMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[SosyalHizmetMerkezi], error) {
	return client.Get[*core.OnemliYerWrapper[SosyalHizmetMerkezi]](ctx, e.Client, "ibb/cbs/toplummerkezleri")
}

// GetYetistirmeYurtlariList fetches data from ibb/cbs/yetistirmeyurtlari.
func (e *SosyalEndpoint) GetYetistirmeYurtlariList(ctx context.Context) (*core.OnemliYerWrapper[SosyalHizmetMerkezi], error) {
	return client.Get[*core.OnemliYerWrapper[SosyalHizmetMerkezi]](ctx, e.Client, "ibb/cbs/yetistirmeyurtlari")
}
