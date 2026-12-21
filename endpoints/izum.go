package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// CKAN resource IDs of İZUM (İzmir Ulaşım Merkezi) datasets.
const (
	IzumHizVeSureResource = "a3bd880f-dfc6-4f65-bbfd-5fcc998268c3"
	IzumVmsPanoResource   = "c1bcea54-bdf6-417f-b807-6d695afed56f"
	IzumAracSayimResource = "25866cc4-298a-4ee7-bfd3-719ea7f530b2"
)

// IzumHizVeSure is a daily speed and travel-time measurement on a main road.
type IzumHizVeSure struct {
	ID      int    `json:"_id"`
	Tarih   string `json:"TARIH"`
	Saat    string `json:"SAAT"`
	Baslama string `json:"BASLAMA"`
	Bitis   string `json:"BITIS"`
	// Hiz is the average speed in km/h.
	Hiz float64 `json:"HIZ"`
	// Sure is the travel time in minutes.
	Sure float64 `json:"SURE"`
}

// IzumVmsPano is a variable message sign on the road network.
type IzumVmsPano struct {
	ID    int    `json:"_id"`
	Vms   string `json:"VMS"`
	Boy   string `json:"BOY"`
	Olcu  string `json:"OLCU"`
	Adres string `json:"ADRES"`
}

// IzumAracSayim is a vehicle count on a main road for one time window.
type IzumAracSayim struct {
	ID          int    `json:"_id"`
	Tarih       string `json:"TARIH"`
	AnaArterAdi string `json:"ANA_ARTER_ADI"`
	Istikamet   string `json:"ISTIKAMET"`
	Baslama     string `json:"BASLAMA"`
	Bitis       string `json:"BITIS"`
	AracSayisi  int    `json:"ARAC_SAYISI"`
	EkSerit     int    `json:"EK_SERIT"`
	Aciklama    string `json:"ACIKLAMA"`
}

// IzumEndpoint contains İZUM traffic datasets from the CKAN datastore.
// Parking lots are under Otopark.GetList and cameras under Trafik.GetKameraList.
type IzumEndpoint struct {
	Client *client.Client
}

// NewIzumEndpoint creates a new IzumEndpoint.
func NewIzumEndpoint(client *client.Client) *IzumEndpoint {
	return &IzumEndpoint{Client: client}
}

// GetAnaArterHizVeSure returns one page of main-road speed and travel-time
// records. Use AllDatastoreRecords with IzumHizVeSureResource for every page.
func (e *IzumEndpoint) GetAnaArterHizVeSure(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[IzumHizVeSure], error) {
	return SearchDatastore[IzumHizVeSure](ctx, e.Client, IzumHizVeSureResource, opts)
}

// GetVmsPanolari returns one page of variable message signs.
func (e *IzumEndpoint) GetVmsPanolari(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[IzumVmsPano], error) {
	return SearchDatastore[IzumVmsPano](ctx, e.Client, IzumVmsPanoResource, opts)
}

// GetAracSayimVerileri returns one page of main-road vehicle counts.
func (e *IzumEndpoint) GetAracSayimVerileri(ctx context.Context, opts CKANDatastoreSearchOptions) (*CKANDatastoreSearchResult[IzumAracSayim], error) {
	return SearchDatastore[IzumAracSayim](ctx, e.Client, IzumAracSayimResource, opts)
}
