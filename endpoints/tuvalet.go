package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// CKAN resource IDs of public toilet datasets.
const (
	TuvaletAkilliResource  = "d87de3c1-9bc0-4a8c-842a-90cd2a30d03a"
	TuvaletModulerResource = "8f6e905d-3f76-45e5-b52a-b89be7d4631b"
)

// AkilliTuvalet is a smart public toilet.
type AkilliTuvalet struct {
	ID       int     `json:"_id"`
	TesisAdi string  `json:"TESIS_ADI"`
	Ilce     string  `json:"ILCE"`
	Mahalle  string  `json:"MAHALLE"`
	Adres    string  `json:"ADRES"`
	Boylam   float64 `json:"BOYLAM"`
	Enlem    float64 `json:"ENLEM"`
}

// ModulerTuvalet is a modular toilet and baby care unit.
type ModulerTuvalet struct {
	ID       int    `json:"_id"`
	Kurum    string `json:"KURUM"`
	TesisAdi string `json:"TESIS_ADI"`
	Ilce     string `json:"ILCE"`
	Mahalle  string `json:"MAHALLE"`
	Adres    string `json:"ADRES"`
	// UcretliMi is "evet" or "hayır". The upstream column name is misspelled.
	UcretliMi               string  `json:"UCLETLI_MI"`
	OdemeSekli              string  `json:"ODEME_SEKLI"`
	EngelliErisimineUygunMu string  `json:"ENGELLI_ERISIMINE_UYGUNMU"`
	BebekBakimOdasi         int     `json:"BEBEK_BAKIM_ODASI"`
	KabinAdedi              int     `json:"KABIN_ADEDI"`
	PisuvarAdedi            int     `json:"PISUVAR_ADEDI"`
	PersonelOdasi           int     `json:"PERSONEL_ODASI"`
	Boylam                  float64 `json:"BOYLAM"`
	Enlem                   float64 `json:"ENLEM"`
}

// TuvaletEndpoint contains public toilet datasets from the CKAN datastore.
type TuvaletEndpoint struct {
	Client *client.Client
}

// NewTuvaletEndpoint creates a new TuvaletEndpoint.
func NewTuvaletEndpoint(client *client.Client) *TuvaletEndpoint {
	return &TuvaletEndpoint{Client: client}
}

// GetAkilliTuvaletler returns one page of smart toilets.
func (e *TuvaletEndpoint) GetAkilliTuvaletler(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[AkilliTuvalet], error) {
	return SearchDatastore[AkilliTuvalet](ctx, e.Client, TuvaletAkilliResource, opts)
}

// GetModulerTuvaletler returns one page of modular toilets.
func (e *TuvaletEndpoint) GetModulerTuvaletler(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[ModulerTuvalet], error) {
	return SearchDatastore[ModulerTuvalet](ctx, e.Client, TuvaletModulerResource, opts)
}
