package endpoints

import (
	"context"
	"fmt"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// IzbanUcretDetay represents IZBAN fare details.
type IzbanUcretDetay struct {
	BinisIstasyonu string  `json:"BinisIstasyonu"`
	InisIstasyonu  string  `json:"InisIstasyonu"`
	ToplamKm       float64 `json:"ToplamKm"`

	TamUcret      float64 `json:"TamUcret"`
	OgrenciUcret  float64 `json:"OgrenciUcret"`
	OgretmenUcret float64 `json:"OgretmenUcret"`
	Yas60Ucret    float64 `json:"Yas60Ucret"`
	SerbestUcret  float64 `json:"SerbestUcret"`

	IadeTam      float64 `json:"IadeTam"`
	IadeOgrenci  float64 `json:"IadeOgrenci"`
	IadeOgretmen float64 `json:"IadeOgretmen"`
	Iade60Yas    float64 `json:"Iade60Yas"`
	IadeSerbest  float64 `json:"IadeSerbest"`

	MinBakiyeTam      float64 `json:"MinBakiyeTam"`
	MinBakiyeOgrenci  float64 `json:"MinBakiyeOgrenci"`
	MinBakiyeOgretmen float64 `json:"MinBakiyeOgretmen"`
	MinBakiye60Yas    float64 `json:"MinBakiye60Yas"`
	MinBakiyeSerbest  float64 `json:"MinBakiyeSerbest"`
}

// IzbanDurakMesafesi represents distance between IZBAN stations.
type IzbanDurakMesafesi struct {
	IstasyonId     string
	IstasyonAdi    string
	IstasyonSirasi string
	Mesafe         string
}

// IzbanEndpoint contains IZBAN related API methods.
// IzbanIstasyon is an İZBAN station. Coordinates are sent as strings.
type IzbanIstasyon struct {
	IstasyonID     int    `json:"IstasyonId"`
	IstasyonAdi    string `json:"IstasyonAdi"`
	IstasyonSirasi int    `json:"IstasyonSirasi"`
	Enlem          string `json:"Enlem"`
	Boylam         string `json:"Boylam"`
}

// IzbanSeferSaati is one departure between two İZBAN stations.
type IzbanSeferSaati struct {
	HareketIstasyonID  int    `json:"HareketIstasyonId"`
	HareketIstasyonAdi string `json:"HareketIstasyonAdi"`
	VarisIstasyonID    int    `json:"VarisIstasyonId"`
	VarisIstasyonAdi   string `json:"VarisIstasyonAdi"`
	HareketSaati       string `json:"HareketSaati"`
	VarisSaati         string `json:"VarisSaati"`
}

type IzbanEndpoint struct {
	Client *client.Client
}

// NewIzbanEndpoint creates a new IzbanEndpoint.
func NewIzbanEndpoint(client *client.Client) *IzbanEndpoint {
	return &IzbanEndpoint{Client: client}
}

// GetTarife fetches the fare details between two stations.
//
// httMi is a flag: 0 means false and any other value means true. The API
// expects the literal "true" or "false" in that path segment and rejects 0 and 1.
func (e *IzbanEndpoint) GetTarife(ctx context.Context, binisIstasyonuId, inisIstasyonuId, aktarma, httMi int) (*IzbanUcretDetay, error) {
	path := fmt.Sprintf("izban/tutarhesaplama/%d/%d/%d/%t", binisIstasyonuId, inisIstasyonuId, aktarma, httMi != 0)
	return client.Get[*IzbanUcretDetay](ctx, e.Client, path)
}

// GetIstasyonList fetches the list of IZBAN stations.
func (e *IzbanEndpoint) GetIstasyonList(ctx context.Context) ([]IzbanIstasyon, error) {
	return client.Get[[]IzbanIstasyon](ctx, e.Client, "izban/istasyonlar")
}

// GetHareketSaatleri fetches departure times between two IZBAN stations.
func (e *IzbanEndpoint) GetHareketSaatleri(ctx context.Context, kalkisIstasyonId, varisIstasyonId int) ([]IzbanSeferSaati, error) {
	path := fmt.Sprintf("izban/sefersaatleri/%d/%d", kalkisIstasyonId, varisIstasyonId)
	return client.Get[[]IzbanSeferSaati](ctx, e.Client, path)
}

// GetDurakMesafeleri fetches distances between stations (CSV).
func (e *IzbanEndpoint) GetDurakMesafeleri(ctx context.Context) ([]IzbanDurakMesafesi, error) {
	url := "https://acikveri.bizizmir.com/dataset/c40b5759-9394-41b0-a479-0e7c53e18072/resource/53ff5f4b-c514-43aa-a4cd-4a12e03976e1/download/izban-duraklar-arasi-mesafe.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ';')
	if err != nil {
		return nil, err
	}

	var results []IzbanDurakMesafesi
	for _, rec := range records {
		results = append(results, IzbanDurakMesafesi{
			IstasyonId:     rec["ISTASYON_ID"],
			IstasyonAdi:    rec["ISTASYON_ADI"],
			IstasyonSirasi: rec["ISTAYON_SIRASI"], // typo in original API
			Mesafe:         rec["MESAFE"],
		})
	}
	return results, nil
}
