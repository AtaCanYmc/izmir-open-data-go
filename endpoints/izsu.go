package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// SuUretimi represents water production distribution.
type SuUretimi struct {
	UretimKaynagi string  `json:"UretimKaynagi"`
	UretimMiktari float64 `json:"UretimMiktari"`
	Yil           int     `json:"Yil"`
	Ay            int     `json:"Ay"`
}

// BarajKuyuUretim represents water production for a specific dam or well.
type BarajKuyuUretim struct {
	TurAdi        string  `json:"TurAdi"`
	BarajKuyuAdi  string  `json:"BarajKuyuAdi"`
	BarajKuyuId   int     `json:"BarajKuyuId"`
	UretimMiktari float64 `json:"UretimMiktari"`
}

// GunlukUretimResponse represents daily water production response.
type GunlukUretimResponse struct {
	UretimTarihi        string            `json:"UretimTarihi"`
	BarajKuyuUretimleri []BarajKuyuUretim `json:"BarajKuyuUretimleri"`
}

// BarajSuDurumu represents the status of dams.
type BarajSuDurumu struct {
	SuDurumu                  float64  `json:"SuDurumu"`
	BarajKuyuAdi              string   `json:"BarajKuyuAdi"`
	SuYuksekligi              float64  `json:"SuYuksekligi"`
	KullanilabilirGolSuHacmi  float64  `json:"KullanılabilirGolSuHacmi"`
	Boylam                    *float64 `json:"Boylam"`
	TuketilebilirSuKapasitesi float64  `json:"TuketilebilirSuKapasitesi"`
	MaksimumSuKapasitesi      float64  `json:"MaksimumSuKapasitesi"`
	BarajSuDurumuGosterimi    *string  `json:"BarajSuDurumuGosterimi"`
	MinimumSuYuksekligi       float64  `json:"MinimumSuYuksekligi"`
	DolulukOrani              float64  `json:"DolulukOrani"`
	DurumTarihi               string   `json:"DurumTarihi"`
	MinimumSuKapasitesi       float64  `json:"MinimumSuKapasitesi"`
	Enlem                     *float64 `json:"Enlem"`
	BarajKuyuId               int      `json:"BarajKuyuId"`
	MaksimumSuYuksekligi      float64  `json:"MaksimumSuYuksekligi"`
}

// IzsuEndpoint contains IZSU related API methods.
type IzsuEndpoint struct {
	Client *client.Client
}

// NewIzsuEndpoint creates a new IzsuEndpoint.
func NewIzsuEndpoint(client *client.Client) *IzsuEndpoint {
	return &IzsuEndpoint{Client: client}
}

// GetSuUretimiDagilimi fetches water production distribution by months and sources.
func (e *IzsuEndpoint) GetSuUretimiDagilimi(ctx context.Context) ([]SuUretimi, error) {
	return client.Get[[]SuUretimi](ctx, e.Client, "izsu/suuretiminindagilimi")
}

// GetGunlukSuUretimi fetches daily water production amounts.
func (e *IzsuEndpoint) GetGunlukSuUretimi(ctx context.Context) (*GunlukUretimResponse, error) {
	return client.Get[*GunlukUretimResponse](ctx, e.Client, "izsu/gunluksuuretimi")
}

// GetBarajDolulukOranlari fetches the occupancy rates of dams.
func (e *IzsuEndpoint) GetBarajDolulukOranlari(ctx context.Context) ([]BarajSuDurumu, error) {
	return client.Get[[]BarajSuDurumu](ctx, e.Client, "izsu/barajdurum")
}
