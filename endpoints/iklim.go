package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// HavaKalitesiOlcum represents air quality measurement.
type HavaKalitesiOlcum struct {
	OlcumTarihi string `json:"OlcumTarihi"`
	BolgeId     int    `json:"BolgeId"`
	BolgeAdi    string `json:"BolgeAdi"`
	GazId       int    `json:"GazId"`
	GazAdi      string `json:"GazAdi"`
	OlcumDegeri string `json:"OlcumDegeri"`
}

// HavaKalitesiIstasyonu represents air quality monitoring station.
type HavaKalitesiIstasyonu struct {
	Bolge       string
	Ilce        string
	IstasyonAdi string
	Enlem       string
	Boylam      string
}

// IklimEndpoint contains climate related API methods.
type IklimEndpoint struct {
	Client *client.Client
}

// NewIklimEndpoint creates a new IklimEndpoint.
func NewIklimEndpoint(client *client.Client) *IklimEndpoint {
	return &IklimEndpoint{Client: client}
}

// GetGununHavaKalitesi fetches the latest air quality measurements.
func (e *IklimEndpoint) GetGununHavaKalitesi(ctx context.Context) ([]HavaKalitesiOlcum, error) {
	return client.Get[[]HavaKalitesiOlcum](ctx, e.Client, "ibb/cevre/havadegerleri")
}

// GetGunlukHavaKalitesiOlcumleri fetches daily air quality measurements for a given date (YYYY-MM-DD).
func (e *IklimEndpoint) GetGunlukHavaKalitesiOlcumleri(ctx context.Context, tarih string) ([]HavaKalitesiOlcum, error) {
	t, err := client.PathSegment(tarih)
	if err != nil {
		return nil, err
	}
	return client.Get[[]HavaKalitesiOlcum](ctx, e.Client, "ibb/cevre/havadegerleri/"+t)
}

// GetHavaKalitesiIstasyonlari fetches air quality monitoring stations (CSV).
func (e *IklimEndpoint) GetHavaKalitesiIstasyonlari(ctx context.Context) ([]HavaKalitesiIstasyonu, error) {
	url := "https://acikveri.bizizmir.com/dataset/3712094a-ded4-40cf-ac94-2102eeb73cbc/resource/7b0edbda-350a-4240-b2c5-a4deb1b4bdfc/download/hava-kalitesi-olcum-istasyonlari.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ';')
	if err != nil {
		return nil, err
	}

	var results []HavaKalitesiIstasyonu
	for _, rec := range records {
		results = append(results, HavaKalitesiIstasyonu{
			Bolge:       rec["BOLGE"],
			Ilce:        rec["ILCE"],
			IstasyonAdi: rec["ISTASYON_ADI"],
			Enlem:       rec["ENLEM"],
			Boylam:      rec["BOYLAM"],
		})
	}
	return results, nil
}
