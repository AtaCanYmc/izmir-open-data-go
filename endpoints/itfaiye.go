package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// CKAN resource IDs of fire department datasets.
const (
	ItfaiyeAcilMudahaleResource  = "4b7a8da1-94ed-487f-8b7a-e13d40a5cd33"
	ItfaiyeEgitimHizmetiResource = "db592f6e-4694-470f-be03-64444fc0bb88"
)

// ItfaiyeGrubu is a fire station group location.
type ItfaiyeGrubu struct {
	core.DefaultOnemliYer
}

// ItfaiyeAcilMudahale is a monthly count of one kind of emergency response.
type ItfaiyeAcilMudahale struct {
	ID            int    `json:"_id"`
	Yil           int    `json:"YIL"`
	Ay            int    `json:"AY"`
	Kategori      string `json:"KATEGORI"`
	MudahaleTipi  string `json:"MUDAHALE_TIPI"`
	MudahaleYeri  string `json:"MUDAHALE_YERI"`
	Ilce          string `json:"ILCE"`
	Mahalle       string `json:"MAHALLE"`
	MudahaleAdedi int    `json:"MUDAHALE_ADEDI"`
}

// ItfaiyeEgitimHizmeti is a monthly count of fire safety training requests.
type ItfaiyeEgitimHizmeti struct {
	ID            int    `json:"_id"`
	Yil           int    `json:"YIL"`
	Ay            int    `json:"AY"`
	Ilce          string `json:"ILCE"`
	Ucretlendirme string `json:"UCRETLENDIRME"`
	// EgitimSuresi is the training length in hours.
	EgitimSuresi float64 `json:"EGITIM_SURESI"`
	TalepEden    string  `json:"TALEP_EDEN"`
	TalepAdedi   int     `json:"TALEP_ADEDI"`
}

// ItfaiyeEndpoint contains fire department methods.
type ItfaiyeEndpoint struct {
	Client *client.Client
}

// NewItfaiyeEndpoint creates a new ItfaiyeEndpoint.
func NewItfaiyeEndpoint(client *client.Client) *ItfaiyeEndpoint {
	return &ItfaiyeEndpoint{Client: client}
}

// GetGruplar fetches fire station groups from ibb/cbs/itfaiyegruplari.
// The service answered with an empty list on 2026-12-21.
func (e *ItfaiyeEndpoint) GetGruplar(ctx context.Context) (*core.OnemliYerWrapper[ItfaiyeGrubu], error) {
	return client.Get[*core.OnemliYerWrapper[ItfaiyeGrubu]](ctx, e.Client, "ibb/cbs/itfaiyegruplari")
}

// GetAcilMudahaleIstatistigi returns one page of emergency response counts.
func (e *ItfaiyeEndpoint) GetAcilMudahaleIstatistigi(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[ItfaiyeAcilMudahale], error) {
	return SearchDatastore[ItfaiyeAcilMudahale](ctx, e.Client, ItfaiyeAcilMudahaleResource, opts)
}

// GetEgitimHizmetleri returns one page of training service counts.
func (e *ItfaiyeEndpoint) GetEgitimHizmetleri(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[ItfaiyeEgitimHizmeti], error) {
	return SearchDatastore[ItfaiyeEgitimHizmeti](ctx, e.Client, ItfaiyeEgitimHizmetiResource, opts)
}
