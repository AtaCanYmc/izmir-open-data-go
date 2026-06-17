package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// SporTesisi represents a sports facility location.
type SporTesisi struct {
	core.DefaultOnemliYer
}

// YuruyusYolu represents a walking/cycling trail.
type YuruyusYolu struct {
	Parkur            string
	Yuruyus           string
	Mesafe            string
	MinimumYukseklik  string
	MaksimumYukseklik string
	Zaman             string
	ZorlukDerecesi    string
	Bisiklet          string
}

// SporEndpoint contains sports related API methods.
type SporEndpoint struct {
	Client *client.Client
}

// NewSporEndpoint creates a new SporEndpoint.
func NewSporEndpoint(client *client.Client) *SporEndpoint {
	return &SporEndpoint{Client: client}
}

// GetHipodromList fetches hippodrome locations.
func (e *SporEndpoint) GetHipodromList(ctx context.Context) (*core.OnemliYerWrapper[SporTesisi], error) {
	return client.Get[*core.OnemliYerWrapper[SporTesisi]](ctx, e.Client, "ibb/cbs/hipodrom")
}

// GetSporSalonlariList fetches sports halls locations.
func (e *SporEndpoint) GetSporSalonlariList(ctx context.Context) (*core.OnemliYerWrapper[SporTesisi], error) {
	return client.Get[*core.OnemliYerWrapper[SporTesisi]](ctx, e.Client, "ibb/cbs/sporsalonlari")
}

// GetStadyumlarList fetches stadium locations.
func (e *SporEndpoint) GetStadyumlarList(ctx context.Context) (*core.OnemliYerWrapper[SporTesisi], error) {
	return client.Get[*core.OnemliYerWrapper[SporTesisi]](ctx, e.Client, "ibb/cbs/stadyumlar")
}

// GetYuruyusYollari fetches walking and cycling trails (CSV).
func (e *SporEndpoint) GetYuruyusYollari(ctx context.Context) ([]YuruyusYolu, error) {
	url := "https://acikveri.bizizmir.com/dataset/48fa21a3-b286-40f2-a286-28aa9dc328df/resource/4896beb8-0139-4135-9475-d790c18bbb19/download/yuruyus-yollar.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ';')
	if err != nil {
		return nil, err
	}

	var results []YuruyusYolu
	for _, rec := range records {
		results = append(results, YuruyusYolu{
			Parkur:            rec["PARKUR"],
			Yuruyus:           rec["YURUYUS"],
			Mesafe:            rec["MESAFE"],
			MinimumYukseklik:  rec["MINIMUM_YUKSEKLIK"],
			MaksimumYukseklik: rec["MAKSIMUM_YUKSEKLIK"],
			Zaman:             rec["ZAMAN"],
			ZorlukDerecesi:    rec["ZORLUK_DERECESI"],
			Bisiklet:          rec["BISIKLET"],
		})
	}
	return results, nil
}
