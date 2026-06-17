package endpoints

import (
	"context"
	"strconv"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// TrafikKamerasi represents a traffic camera location.
type TrafikKamerasi struct {
	Adi    string
	Enlem  float64
	Boylam float64
}

// TrafikEndpoint contains traffic related API methods.
type TrafikEndpoint struct {
	Client *client.Client
}

// NewTrafikEndpoint creates a new TrafikEndpoint.
func NewTrafikEndpoint(client *client.Client) *TrafikEndpoint {
	return &TrafikEndpoint{Client: client}
}

// GetKameraList fetches traffic camera locations (CSV).
func (e *TrafikEndpoint) GetKameraList(ctx context.Context) ([]TrafikKamerasi, error) {
	url := "https://acikveri.bizizmir.com/dataset/a5cda2f2-ccbd-4fac-a4bb-c691abff28f1/resource/b91cb15d-05c6-45b7-8a75-48e030aad368/download/trafikkameralari.csv"
	records, err := client.GetCSV(ctx, e.Client, url, ';')
	if err != nil {
		return nil, err
	}

	var results []TrafikKamerasi
	for _, rec := range records {
		enlem, _ := strconv.ParseFloat(rec["ENLEM"], 64)
		boylam, _ := strconv.ParseFloat(rec["BOYLAM"], 64)
		results = append(results, TrafikKamerasi{
			Adi:    rec["ADI"],
			Enlem:  enlem,
			Boylam: boylam,
		})
	}
	return results, nil
}
