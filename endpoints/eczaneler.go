package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// Eczane represents a pharmacy location and information.
type Eczane struct {
	Adi           string `json:"Adi"`
	Telefon       string `json:"Telefon"`
	Adres         string `json:"Adres"`
	Bolge         string `json:"Bolge"`
	BolgeAciklama string `json:"BolgeAciklama"`
	LokasyonX     string `json:"LokasyonX"`
	LokasyonY     string `json:"LokasyonY"`
	Tarih         string `json:"Tarih"`
}

// EczanelerEndpoint contains pharmacy related API methods.
type EczanelerEndpoint struct {
	Client *client.Client
}

// NewEczanelerEndpoint creates a new EczanelerEndpoint.
func NewEczanelerEndpoint(client *client.Client) *EczanelerEndpoint {
	return &EczanelerEndpoint{Client: client}
}

// GetNobetciList fetches the list of pharmacies on duty.
func (e *EczanelerEndpoint) GetNobetciList(ctx context.Context) ([]Eczane, error) {
	return client.Get[[]Eczane](ctx, e.Client, "ibb/nobetcieczaneler")
}

// GetList fetches the full list of pharmacies.
func (e *EczanelerEndpoint) GetList(ctx context.Context) ([]Eczane, error) {
	return client.Get[[]Eczane](ctx, e.Client, "ibb/eczaneler")
}
