package endpoints

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// YaklasanOtobus represents an approaching bus to a stop.
type YaklasanOtobus struct {
	KalanDurakSayisi   int     `json:"KalanDurakSayisi"`
	HattinYonu         int     `json:"HattinYonu"`
	KoorY              float64 `json:"KoorY"`
	BisikletAparatliMi bool    `json:"BisikletAparatliMi"`
	KoorX              float64 `json:"KoorX"`
	EngelliMi          bool    `json:"EngelliMi"`
	HatNumarasi        int     `json:"HatNumarasi"`
	HatAdi             string  `json:"HatAdi"`
	OtobusId           int     `json:"OtobusId"`
}

// HatOtobusKonumlariResponse represents response containing bus locations.
type HatOtobusKonumlariResponse struct {
	HataMesaj          string           `json:"HataMesaj"`
	HatOtobusKonumlari []YaklasanOtobus `json:"HatOtobusKonumlari"`
}

// EshotHat represents an ESHOT bus line.
type EshotHat struct {
	HatNo            int
	HatAdi           string
	GuzergahAciklama string
	Aciklama         string
	HatBaslangic     string
	HatBitis         string
}

// EshotEndpoint contains ESHOT related API methods.
// EshotYakinDurak is a stop returned by GetYakinDurakList.
type EshotYakinDurak struct {
	DurakID string  `json:"durakId"`
	Adi     string  `json:"adi"`
	Enlem   float64 `json:"enlem"`
	Boylam  float64 `json:"boylam"`
	// Mesafe is the distance from the queried point in meters.
	Mesafe float64 `json:"mesafe"`
}

type EshotEndpoint struct {
	Client *client.Client
}

// NewEshotEndpoint creates a new EshotEndpoint.
func NewEshotEndpoint(client *client.Client) *EshotEndpoint {
	return &EshotEndpoint{Client: client}
}

// GetHatlar fetches the list of ESHOT bus lines (CSV).
func (e *EshotEndpoint) GetHatlar(ctx context.Context) ([]EshotHat, error) {
	url := "https://openfiles.izmir.bel.tr/211488/docs/eshot-otobus-hatlari.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ';')
	if err != nil {
		return nil, err
	}

	var results []EshotHat
	for _, rec := range records {
		hatNo, _ := strconv.Atoi(rec["HAT_NO"])
		results = append(results, EshotHat{
			HatNo:            hatNo,
			HatAdi:           rec["HAT_ADI"],
			GuzergahAciklama: rec["GUZERGAH_ACIKLAMA"],
			Aciklama:         rec["ACIKLAMA"],
			HatBaslangic:     rec["HAT_BASLANGIC"],
			HatBitis:         rec["HAT_BITIS"],
		})
	}
	return results, nil
}

// GetDuragaYaklasanOtobusList fetches approaching buses to a specific stop.
func (e *EshotEndpoint) GetDuragaYaklasanOtobusList(ctx context.Context, durakId int) ([]YaklasanOtobus, error) {
	path := fmt.Sprintf("iztek/duragayaklasanotobusler/%d", durakId)
	return client.Get[[]YaklasanOtobus](ctx, e.Client, path)
}

// GetHattinYaklasanOtobusleri fetches approaching buses of a specific line to a specific stop.
func (e *EshotEndpoint) GetHattinYaklasanOtobusleri(ctx context.Context, hatId, durakId int) ([]YaklasanOtobus, error) {
	path := fmt.Sprintf("iztek/hattinyaklasanotobusleri/%d/%d", hatId, durakId)
	return client.Get[[]YaklasanOtobus](ctx, e.Client, path)
}

// GetHatOtobusKonumlari fetches the current locations of buses for a given line.
func (e *EshotEndpoint) GetHatOtobusKonumlari(ctx context.Context, hatId int) (*HatOtobusKonumlariResponse, error) {
	path := fmt.Sprintf("iztek/hatotobuskonumlari/%d", hatId)
	return client.Get[*HatOtobusKonumlariResponse](ctx, e.Client, path)
}

// GetYakinDurakList fetches the stops nearest to a WGS 84 point, closest first.
// enlem is the latitude and boylam the longitude.
func (e *EshotEndpoint) GetYakinDurakList(ctx context.Context, enlem, boylam float64) ([]EshotYakinDurak, error) {
	if math.IsNaN(enlem) || math.IsNaN(boylam) || enlem < -90 || enlem > 90 || boylam < -180 || boylam > 180 {
		return nil, fmt.Errorf("eshot: invalid coordinates enlem=%v boylam=%v", enlem, boylam)
	}
	// The service takes x as longitude and y as latitude, and answers 404
	// unless both coordinate systems are given.
	q := url.Values{}
	q.Set("x", strconv.FormatFloat(boylam, 'f', -1, 64))
	q.Set("y", strconv.FormatFloat(enlem, 'f', -1, 64))
	q.Set("inCoordSys", "EPSG:4326")
	q.Set("outCoordSys", "EPSG:4326")
	return client.Get[[]EshotYakinDurak](ctx, e.Client, "ibb/cbs/noktayayakinduraklar?"+q.Encode())
}
