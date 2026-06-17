package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// IzmirimKartDolumNoktasi represents an IzmirimKart top-up location.
type IzmirimKartDolumNoktasi struct {
	Address   string
	Longitude string
	Latitude  string
}

// IzmirimKartEndpoint contains IzmirimKart related API methods.
type IzmirimKartEndpoint struct {
	Client *client.Client
}

// NewIzmirimKartEndpoint creates a new IzmirimKartEndpoint.
func NewIzmirimKartEndpoint(client *client.Client) *IzmirimKartEndpoint {
	return &IzmirimKartEndpoint{Client: client}
}

// GetDolumNoktalari fetches IzmirimKart top-up locations (CSV).
func (e *IzmirimKartEndpoint) GetDolumNoktalari(ctx context.Context) ([]IzmirimKartDolumNoktasi, error) {
	url := "https://acikveri.bizizmir.com/dataset/a0bb148a-f1f0-4a68-a534-4a273573d132/resource/7a3efbec-fa4f-4b1e-9f9a-ac28f3608b40/download/izmirimkart-dolum-noktalari.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ';')
	if err != nil {
		return nil, err
	}

	var results []IzmirimKartDolumNoktasi
	for _, rec := range records {
		results = append(results, IzmirimKartDolumNoktasi{
			Address:   rec["ADDRESS"],
			Longitude: rec["LONGITUDE"],
			Latitude:  rec["LATITUDE"],
		})
	}
	return results, nil
}
