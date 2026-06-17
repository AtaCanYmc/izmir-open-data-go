package endpoints

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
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

// GetYakinDurakList fetches nearby stops based on coordinates.
// Note: This endpoint returns 404 in the original API and is considered deprecated.
func (e *EshotEndpoint) GetYakinDurakList(ctx context.Context, enlem, boylam float64) (*core.OnemliYerWrapper[core.DefaultOnemliYer], error) {
	path := fmt.Sprintf("ibb/cbs/noktayayakinduraklar?x=%f&y=%f", enlem, boylam)
	// Some endpoints use form-encoded values in URL but query params here.
	// Also this endpoint is currently broken on izmir open data API side.
	return client.Get[*core.OnemliYerWrapper[core.DefaultOnemliYer]](ctx, e.Client, path)
}
