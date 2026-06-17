package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// KamuKurumu represents a point of interest.
type KamuKurumu struct {
	core.DefaultOnemliYer
}

// KamuEndpoint contains API methods.
type KamuEndpoint struct {
	Client *client.Client
}

// NewKamuEndpoint creates a new KamuEndpoint.
func NewKamuEndpoint(client *client.Client) *KamuEndpoint {
	return &KamuEndpoint{Client: client}
}

// GetBankalarList fetches data from ibb/cbs/bankalar.
func (e *KamuEndpoint) GetBankalarList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/bankalar")
}

// GetBelediyelerList fetches data from ibb/cbs/belediyeler.
func (e *KamuEndpoint) GetBelediyelerList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/belediyeler")
}

// GetBolgeMudurlukleriList fetches data from ibb/cbs/bolgemudurlukleri.
func (e *KamuEndpoint) GetBolgeMudurlukleriList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/bolgemudurlukleri")
}

// GetDefterdarliklarList fetches data from ibb/cbs/defterdarliklar.
func (e *KamuEndpoint) GetDefterdarliklarList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/defterdarliklar")
}

// GetDerneklerList fetches data from ibb/cbs/dernekler.
func (e *KamuEndpoint) GetDerneklerList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/dernekler")
}

// GetEvlendirmeDaireleriList fetches data from ibb/cbs/evlendirmedaireleri.
func (e *KamuEndpoint) GetEvlendirmeDaireleriList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/evlendirmedaireleri")
}

// GetIlIlceMudurlukleriList fetches data from ibb/cbs/ilveilcemudurlukleri.
func (e *KamuEndpoint) GetIlIlceMudurlukleriList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/ilveilcemudurlukleri")
}

// GetItfaiyeGruplariList fetches data from ibb/cbs/itfaiyegruplari.
func (e *KamuEndpoint) GetItfaiyeGruplariList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/itfaiyegruplari")
}

// GetKonsolosluklarList fetches data from ibb/cbs/konsolosluklar.
func (e *KamuEndpoint) GetKonsolosluklarList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/konsolosluklar")
}

// GetMeslekOdalariList fetches data from ibb/cbs/meslekodalari.
func (e *KamuEndpoint) GetMeslekOdalariList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/meslekodalari")
}

// GetNoterlerList fetches data from ibb/cbs/noterler.
func (e *KamuEndpoint) GetNoterlerList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/noterler")
}

// GetNufusMudurlukleriList fetches data from ibb/cbs/nufusmudurlukleri.
func (e *KamuEndpoint) GetNufusMudurlukleriList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/nufusmudurlukleri")
}

// GetPttList fetches data from ibb/cbs/ptt.
func (e *KamuEndpoint) GetPttList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/ptt")
}

// GetTurizmDanismaList fetches data from ibb/cbs/turizmdanisma.
func (e *KamuEndpoint) GetTurizmDanismaList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/turizmdanisma")
}

// GetVergiDaireleriList fetches data from ibb/cbs/vergidaireleri.
func (e *KamuEndpoint) GetVergiDaireleriList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/vergidaireleri")
}

// GetMaskematikNoktalariList fetches data from ibb/cbs/maskematiknoktalari.
func (e *KamuEndpoint) GetMaskematikNoktalariList(ctx context.Context) (*core.OnemliYerWrapper[KamuKurumu], error) {
	return client.Get[*core.OnemliYerWrapper[KamuKurumu]](ctx, e.Client, "ibb/cbs/maskematiknoktalari")
}
