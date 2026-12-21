package endpoints

import (
	"context"
	"fmt"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// IzmirEtkinlik represents an event in the event list.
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

// EtkinlikMerkeziDetay describes the venue in an event detail response.
type EtkinlikMerkeziDetay struct {
	ID         int    `json:"Id"`
	Adi        string `json:"Adi"`
	Hakkinda   string `json:"Hakkinda"`
	Aciklama   string `json:"Aciklama"`
	Adres      string `json:"Adres"`
	Telefon    string `json:"Telefon"`
	Iletisim   string `json:"Iletisim"`
	Ulasim     string `json:"Ulasim"`
	KoordinatX string `json:"KoordinatX"`
	KoordinatY string `json:"KoordinatY"`
	Resim      string `json:"Resim"`
}

// EtkinlikSeansi describes an event session and its ticket information.
type EtkinlikSeansi struct {
	DolulukOrani         float64 `json:"DolulukOranı"`
	BiletSatisAciklama   string  `json:"BiletSatisAciklama"`
	BiletSatisLinki      *string `json:"BiletSatisLinki"`
	UcretsizMi           bool    `json:"UcretsizMi"`
	SeansBaslangicTarihi string  `json:"SeansBaslangicTarihi"`
	SeansBitisTarihi     string  `json:"SeansBitisTarihi"`
	SatisaSunusTarihi    string  `json:"SatisaSunusTarihi"`
}

// IzmirEtkinlikDetay holds the event description, venue and sessions.
// The detail service can return HTTP 200 with every field set to null.
type IzmirEtkinlikDetay struct {
	Tur             *string               `json:"Tur"`
	Aciklama        *string               `json:"Aciklama"`
	Adi             *string               `json:"Adi"`
	KucukAfis       *string               `json:"KucukAfis"`
	EtkinlikMerkezi *EtkinlikMerkeziDetay `json:"EtkinlikMerkezi"`
	SeansListesi    []EtkinlikSeansi      `json:"SeansListesi"`
	Resim           *string               `json:"Resim"`
	AciklamaOzeti   *string               `json:"AciklamaOzeti"`
	EtkinlikUrl     *string               `json:"EtkinlikUrl"`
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
func (e *EtkinliklerEndpoint) GetEtkinlikById(ctx context.Context, etkinlikId int) (*IzmirEtkinlikDetay, error) {
	path := fmt.Sprintf("ibb/kultursanat/etkinlikler/%d", etkinlikId)
	return client.Get[*IzmirEtkinlikDetay](ctx, e.Client, path)
}
