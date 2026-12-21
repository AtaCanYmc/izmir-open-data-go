package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// PazarYerleri represents a marketplace location.
type PazarYerleri struct {
	core.DefaultOnemliYer
}

// HalFiyat represents the price of a product in the wholesale market.
type HalFiyat struct {
	OrtalamaUcret float64 `json:"OrtalamaUcret"`
	MalAdi        string  `json:"MalAdi"`
	Birim         string  `json:"Birim"`
	AsgariUcret   float64 `json:"AsgariUcret"`
	AzamiUcret    float64 `json:"AzamiUcret"`
	MalId         int     `json:"MalId"`
	Tarih         *string `json:"tarih"`
	HalTuru       int     `json:"HalTuru"`
	MalTipId      int     `json:"MalTipId"`
	MalTipAdi     string  `json:"MalTipAdi"`
	Gorsel        string  `json:"Gorsel"`
}

// HalFiyatResponse represents the response containing wholesale market prices.
type HalFiyatResponse struct {
	BultenTarihi    string     `json:"BultenTarihi"`
	HalFiyatListesi []HalFiyat `json:"HalFiyatListesi"`
}

// PazarlarEndpoint contains marketplace related API methods.
type PazarlarEndpoint struct {
	Client *client.Client
}

// NewPazarlarEndpoint creates a new PazarlarEndpoint.
func NewPazarlarEndpoint(client *client.Client) *PazarlarEndpoint {
	return &PazarlarEndpoint{Client: client}
}

// GetList fetches the list of marketplaces.
func (e *PazarlarEndpoint) GetList(ctx context.Context) (*core.OnemliYerWrapper[PazarYerleri], error) {
	return client.Get[*core.OnemliYerWrapper[PazarYerleri]](ctx, e.Client, "ibb/cbs/pazaryerleri")
}

// GetBalikHalFiyatlari fetches fish wholesale market prices for a given date (YYYY-MM-DD).
func (e *PazarlarEndpoint) GetBalikHalFiyatlari(ctx context.Context, tarih string) (*HalFiyatResponse, error) {
	t, err := client.PathSegment(tarih)
	if err != nil {
		return nil, err
	}
	return client.Get[*HalFiyatResponse](ctx, e.Client, "ibb/halfiyatlari/balik/"+t)
}

// GetSebzeMeyveHalFiyatlari fetches vegetable and fruit wholesale market prices for a given date (YYYY-MM-DD).
func (e *PazarlarEndpoint) GetSebzeMeyveHalFiyatlari(ctx context.Context, tarih string) (*HalFiyatResponse, error) {
	t, err := client.PathSegment(tarih)
	if err != nil {
		return nil, err
	}
	return client.Get[*HalFiyatResponse](ctx, e.Client, "ibb/halfiyatlari/sebzemeyve/"+t)
}
