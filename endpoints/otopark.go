package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// OccupancyTotal represents total parking capacity and occupancy.
type OccupancyTotal struct {
	Free     int `json:"free"`
	Occupied int `json:"occupied"`
}

// OccupancyDisabled represents disabled parking capacity and occupancy.
type OccupancyDisabled struct {
	Free     int `json:"free"`
	Occupied int `json:"occupied"`
}

// Occupancy represents the full occupancy status.
type Occupancy struct {
	Total    OccupancyTotal     `json:"total"`
	Disabled *OccupancyDisabled `json:"disabled"`
}

// Accessibility represents accessibility features.
type Accessibility struct {
	LpgAllowed bool    `json:"lpgAllowed"`
	Disabled   bool    `json:"disabled"`
	MaxLength  float64 `json:"maxLength"`
	MaxHeight  float64 `json:"maxHeight"`
	MaxWidth   float64 `json:"maxWidth"`
}

// Poi represents point of interest connections.
type Poi struct {
	MetroStation bool `json:"metroStation"`
	TrainStation bool `json:"trainStation"`
	BusStation   bool `json:"busStation"`
	TramStation  bool `json:"tramStation"`
}

// Payment represents payment methods accepted.
type Payment struct {
	Cash bool `json:"cash"`
	Card bool `json:"card"`
	Sms  bool `json:"sms"`
}

// Accessories represents accessories available at the parking lot.
type Accessories struct {
	Covered bool `json:"covered"`
	Barrier bool `json:"barrier"`
	Cctv    bool `json:"cctv"`
}

// OtoparkBilgisi represents a parking lot's detailed information.
type OtoparkBilgisi struct {
	Ufid          string            `json:"ufid"`
	Name          string            `json:"name"`
	Status        string            `json:"status"`
	Type          string            `json:"type"`
	Provider      string            `json:"provider"`
	Lat           float64           `json:"lat"`
	Lng           float64           `json:"lng"`
	IsPaid        bool              `json:"isPaid"`
	Nonstop       bool              `json:"nonstop"`
	OpeningHours  map[string]string `json:"openingHours"`
	Occupancy     Occupancy         `json:"occupancy"`
	Accessibility Accessibility     `json:"accessibility"`
	Poi           Poi               `json:"poi"`
	Payment       Payment           `json:"payment"`
	Accessories   Accessories       `json:"accessories"`
}

// OtoparkEndpoint contains parking related API methods.
type OtoparkEndpoint struct {
	Client *client.Client
}

// NewOtoparkEndpoint creates a new OtoparkEndpoint.
func NewOtoparkEndpoint(client *client.Client) *OtoparkEndpoint {
	return &OtoparkEndpoint{Client: client}
}

// GetList fetches the list and occupancy info of parking lots.
//
// The upstream service can take close to a minute to respond, longer than the
// default 30-second client timeout. Pass an HTTP client with a longer timeout
// through client.WithHTTPClient if requests time out.
func (e *OtoparkEndpoint) GetList(ctx context.Context) ([]OtoparkBilgisi, error) {
	return client.Get[[]OtoparkBilgisi](ctx, e.Client, "ibb/izum/otoparklar")
}

// OtoparkUcretResource is the CKAN resource ID of parking fees.
const OtoparkUcretResource = "b45d2e9f-f258-476e-a12d-d0ff62471ee0"

// OtoparkUcreti holds the fees of one parking lot in Turkish lira. A nil
// value means the lot has no fee for that period. The upstream columns are
// labels such as "0-2 saat", kept here as JSON tags.
type OtoparkUcreti struct {
	ID                         int      `json:"_id"`
	OtoparkAdi                 string   `json:"Otopark / Fiyat"`
	Saat0_1                    *float64 `json:"0-1 Saat"`
	Saat0_2                    *float64 `json:"0-2 saat"`
	Saat2_4                    *float64 `json:"2-4 saat"`
	Saat4_6                    *float64 `json:"4-6 saat"`
	Saat0_3                    string   `json:"0-3 saat"`
	Saat0_6                    *float64 `json:"0-6 saat"`
	Saat3_6                    string   `json:"3-6 saat"`
	Saat6_12                   *float64 `json:"6-12 saat"`
	Saat1_12                   *float64 `json:"1-12 saat"`
	Saat0_12                   *float64 `json:"0-12 saat"`
	Saat12_24                  *float64 `json:"12-24 saat"`
	Saat0_24                   *float64 `json:"0-24 saat"`
	Motosiklet0_12             *float64 `json:"0-12 Saat(Motosiklet )"`
	Motosiklet12_24            *float64 `json:"12-24 Saat(Motosiklet )"`
	Motosiklet0_24             *float64 `json:"0-24 Saat(Motosiklet )"`
	KayipBilet                 *float64 `json:"Kayıp Bilet"`
	AylikAboneUcreti           *float64 `json:"Aylık Abone Ücreti"`
	AylikAlanAbonelikUcreti    *float64 `json:"Aylık Alan Abonelik Ücreti"`
	MotosikletAylikAboneUcreti *float64 `json:"Motosiklet Aylık Abone Ücreti"`
	Engelli0_12                *float64 `json:"0-12 Saat(Engelli Aracı )"`
	Engelli12_24               *float64 `json:"12-24 Saat(Engelli Aracı )"`
	Engelli0_24                *float64 `json:"0-24 Saat(Engelli Aracı )"`
}

// GetUcretler fetches one page of parking fees from the CKAN datastore.
// A zero limit uses the portal default of 100.
func (e *OtoparkEndpoint) GetUcretler(ctx context.Context, limit int, offset int) (*CKANDatastoreSearchResult[OtoparkUcreti], error) {
	return SearchDatastore[OtoparkUcreti](ctx, e.Client, OtoparkUcretResource, CKANDatastoreSearchOptions{Limit: limit, Offset: offset})
}
