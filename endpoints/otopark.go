package endpoints

import (
	"context"
	"strconv"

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

// GetUcretler fetches Izmir parking fees using CKAN datastore search.
func (e *OtoparkEndpoint) GetUcretler(ctx context.Context, limit int, offset int) (map[string]interface{}, error) {
	params := map[string]string{
		"resource_id": "b45d2e9f-f258-476e-a12d-d0ff62471ee0",
		"limit":       strconv.Itoa(limit),
		"offset":      strconv.Itoa(offset),
	}
	return client.GetCKAN[map[string]interface{}](ctx, e.Client, "datastore_search", params)
}
