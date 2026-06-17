package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// KulturMekani represents a point of interest.
type KulturMekani struct {
	core.DefaultOnemliYer
}

// KutuphaneEndpoint contains API methods.
type KutuphaneEndpoint struct {
	Client *client.Client
}

// NewKutuphaneEndpoint creates a new KutuphaneEndpoint.
func NewKutuphaneEndpoint(client *client.Client) *KutuphaneEndpoint {
	return &KutuphaneEndpoint{Client: client}
}

// GetKutuphanelerList fetches data from ibb/cbs/kutuphaneler.
func (e *KutuphaneEndpoint) GetKutuphanelerList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/kutuphaneler")
}

// GetKulturMerkezleriList fetches data from ibb/cbs/kulturmerkezleri.
func (e *KutuphaneEndpoint) GetKulturMerkezleriList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/kulturmerkezleri")
}

// GetOperaVeBaleList fetches data from ibb/cbs/operavebale.
func (e *KutuphaneEndpoint) GetOperaVeBaleList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/operavebale")
}

// GetGaleriVeSalonlarList fetches data from ibb/cbs/galerivesalonlar.
func (e *KutuphaneEndpoint) GetGaleriVeSalonlarList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/galerivesalonlar")
}

// GetSenfoniOrkestrasiList fetches data from ibb/cbs/senfoniorkestrasi.
func (e *KutuphaneEndpoint) GetSenfoniOrkestrasiList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/senfoniorkestrasi")
}

// GetSinemalarList fetches data from ibb/cbs/sinemalar.
func (e *KutuphaneEndpoint) GetSinemalarList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/sinemalar")
}

// GetTiyatrolarList fetches data from ibb/cbs/tiyatrolar.
func (e *KutuphaneEndpoint) GetTiyatrolarList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/tiyatrolar")
}

// GetMuzelerList fetches data from ibb/cbs/muzeler.
func (e *KutuphaneEndpoint) GetMuzelerList(ctx context.Context) (*core.OnemliYerWrapper[KulturMekani], error) {
	return client.Get[*core.OnemliYerWrapper[KulturMekani]](ctx, e.Client, "ibb/cbs/muzeler")
}
