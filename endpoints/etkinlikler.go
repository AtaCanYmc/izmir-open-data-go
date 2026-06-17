package endpoints

import (
	"context"
	"fmt"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// IzmirEtkinlik represents an event in Izmir.
type IzmirEtkinlik struct {
	Tur                   string  `json:"Tur"`
	Id                    int     `json:"Id"`
	Adi                   string  `json:"Adi"`
	EtkinlikBitisTarihi   string  `json:"EtkinlikBitisTarihi"`
	KucukAfis             string  `json:"KucukAfis"`
	EtkinlikMerkezi       string  `json:"EtkinlikMerkezi"`
	KisaAciklama          string  `json:"KisaAciklama"`
	BiletSatisLinki       *string `json:"BiletSatisLinki"`
	UcretsizMi            bool    `json:"UcretsizMi"`
	Resim                 string  `json:"Resim"`
	EtkinlikUrl           string  `json:"EtkinlikUrl"`
	EtkinlikBaslamaTarihi string  `json:"EtkinlikBaslamaTarihi"`
}

// EtkinliklerEndpoint contains event related API methods.
type EtkinliklerEndpoint struct {
	Client *client.Client
}

// NewEtkinliklerEndpoint creates a new EtkinliklerEndpoint.
func NewEtkinliklerEndpoint(client *client.Client) *EtkinliklerEndpoint {
	return &EtkinliklerEndpoint{Client: client}
}

// GetList fetches the list of current cultural and art events.
func (e *EtkinliklerEndpoint) GetList(ctx context.Context) ([]IzmirEtkinlik, error) {
	return client.Get[[]IzmirEtkinlik](ctx, e.Client, "ibb/kultursanat/etkinlikler")
}

// GetEtkinlikById fetches the details of a specific event by its ID.
func (e *EtkinliklerEndpoint) GetEtkinlikById(ctx context.Context, etkinlikId int) (*IzmirEtkinlik, error) {
	path := fmt.Sprintf("ibb/kultursanat/etkinlikler/%d", etkinlikId)
	return client.Get[*IzmirEtkinlik](ctx, e.Client, path)
}
