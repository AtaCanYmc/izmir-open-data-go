package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// MetroIstasyonu represents a Metro station.
type MetroIstasyonu struct {
	IstasyonId int     `json:"IstasyonId"`
	Adi        string  `json:"Adi"`
	Enlem      float64 `json:"Enlem"`
	Boylam     float64 `json:"Boylam"`
	AktifMi    bool    `json:"AktifMi"`
	Sira       int     `json:"Sira"`
}

// MetroDurakMesafesi represents distance between Metro stations.
type MetroDurakMesafesi struct {
	IstasyonId     string
	IstasyonAdi    string
	IstasyonSirasi string
	Mesafe         string
}

// MetroEndpoint contains Metro related API methods.
type MetroEndpoint struct {
	Client *client.Client
}

// NewMetroEndpoint creates a new MetroEndpoint.
func NewMetroEndpoint(client *client.Client) *MetroEndpoint {
	return &MetroEndpoint{Client: client}
}

// GetIstasyonList fetches Metro stations.
func (e *MetroEndpoint) GetIstasyonList(ctx context.Context) ([]MetroIstasyonu, error) {
	return client.Get[[]MetroIstasyonu](ctx, e.Client, "metro/istasyonlar")
}

// GetDurakMesafeleri fetches distances between Metro stations (CSV).
func (e *MetroEndpoint) GetDurakMesafeleri(ctx context.Context) ([]MetroDurakMesafesi, error) {
	url := "https://acikveri.bizizmir.com/dataset/b43d973e-8b98-4572-a944-dc39373ab7cb/resource/9a503344-25d5-4f34-8811-65e3108303ca/download/metro-durak-mesafeleri.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ',') // Note: Metro CSV uses comma
	if err != nil {
		return nil, err
	}

	var results []MetroDurakMesafesi
	for _, rec := range records {
		results = append(results, MetroDurakMesafesi{
			IstasyonId:     rec["ISTASYON_ID"],
			IstasyonAdi:    rec["ISTASYON_ADI"],
			IstasyonSirasi: rec["ISTASYON_SIRASI"],
			Mesafe:         rec["MESAFE"],
		})
	}
	return results, nil
}

// MetroSeferSaati is one service-frequency band of the metro.
type MetroSeferSaati struct {
	SeferID int `json:"SeferId"`
	// Aralik is the headway in minutes and may be fractional, such as 7.5.
	Aralik         float64 `json:"Aralik"`
	BaslangicSaati string  `json:"BaslangicSaati"`
	BitisSaati     string  `json:"BitisSaati"`
	Sira           int     `json:"Sira"`
	// TarifeID is 1 for weekdays, 2 for Saturday and 3 for Sunday.
	TarifeID int `json:"TarifeId"`
}

// GetSeferSaatleri fetches metro service frequencies.
func (e *MetroEndpoint) GetSeferSaatleri(ctx context.Context) ([]MetroSeferSaati, error) {
	return client.Get[[]MetroSeferSaati](ctx, e.Client, "metro/sefersaatleri")
}
