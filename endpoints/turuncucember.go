package endpoints

import (
	"context"
	"fmt"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// TuruncuCemberIsletme is a business holding the Turuncu Çember certificate.
type TuruncuCemberIsletme struct {
	ID            int    `json:"Id"`
	TicariUnvan   string `json:"TicariUnvan"`
	TabelaAdi     string `json:"TabelaAdi"`
	FaaliyetAlani string `json:"FaaliyetAlani"`
	FaaliyetID    int    `json:"FaaliyetId"`
	// LokasyonX holds the latitude and LokasyonY the longitude, as strings.
	LokasyonX     string `json:"LokasyonX"`
	LokasyonY     string `json:"LokasyonY"`
	EklenmeTarihi string `json:"EklenmeTarihi"`
}

// TuruncuCemberSayilar holds certificate application totals.
type TuruncuCemberSayilar struct {
	BasvuruSayisi   int `json:"BasvuruSayisi"`
	IslemdeBekleyen int `json:"IslemdeBekleyen"`
	KabulEdilen     int `json:"KabulEdilen"`
	Reddedilen      int `json:"Reddedilen"`
}

// TuruncuCemberEndpoint contains Turuncu Çember certificate methods.
type TuruncuCemberEndpoint struct {
	Client *client.Client
}

// NewTuruncuCemberEndpoint creates a new TuruncuCemberEndpoint.
func NewTuruncuCemberEndpoint(client *client.Client) *TuruncuCemberEndpoint {
	return &TuruncuCemberEndpoint{Client: client}
}

// GetIsletmeler fetches all certified businesses.
func (e *TuruncuCemberEndpoint) GetIsletmeler(ctx context.Context) ([]TuruncuCemberIsletme, error) {
	return client.Get[[]TuruncuCemberIsletme](ctx, e.Client, "ibb/turuncucember/isletmeler")
}

// GetIsletme fetches one certified business by ID.
func (e *TuruncuCemberEndpoint) GetIsletme(ctx context.Context, id int) (*TuruncuCemberIsletme, error) {
	return client.Get[*TuruncuCemberIsletme](ctx, e.Client, fmt.Sprintf("ibb/turuncucember/isletme/%d", id))
}

// GetSayilar fetches certificate application totals.
func (e *TuruncuCemberEndpoint) GetSayilar(ctx context.Context) (*TuruncuCemberSayilar, error) {
	return client.Get[*TuruncuCemberSayilar](ctx, e.Client, "ibb/turuncucember/sayilar")
}
