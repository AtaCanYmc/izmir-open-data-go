package endpoints

import (
	"context"
	"fmt"
	"iter"
	"math"
	"net/url"
	"strconv"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// YaklasanOtobus represents an approaching bus to a stop.
type YaklasanOtobus struct {
	KalanDurakSayisi   int     `json:"KalanDurakSayisi"`
	HattinYonu         int     `json:"HattinYonu"`
	KoorY              float64 `json:"KoorY"`
	BisikletAparatliMi bool    `json:"BisikletAparatliMi"`
	KoorX              float64 `json:"KoorX"`
	EngelliMi          bool    `json:"EngelliMi"`
	HatNumarasi        int     `json:"HatNumarasi"`
	HatAdi             string  `json:"HatAdi"`
	OtobusId           int     `json:"OtobusId"`
}

// HatOtobusKonumlariResponse represents response containing bus locations.
type HatOtobusKonumlariResponse struct {
	HataMesaj          string           `json:"HataMesaj"`
	HatOtobusKonumlari []YaklasanOtobus `json:"HatOtobusKonumlari"`
}

// EshotHat represents an ESHOT bus line.
type EshotHat struct {
	HatNo            int
	HatAdi           string
	GuzergahAciklama string
	Aciklama         string
	HatBaslangic     string
	HatBitis         string
}

// EshotEndpoint contains ESHOT related API methods.
// EshotYakinDurak is a stop returned by GetYakinDurakList.
type EshotYakinDurak struct {
	DurakID string  `json:"durakId"`
	Adi     string  `json:"adi"`
	Enlem   float64 `json:"enlem"`
	Boylam  float64 `json:"boylam"`
	// Mesafe is the distance from the queried point in meters.
	Mesafe float64 `json:"mesafe"`
}

type EshotEndpoint struct {
	Client *client.Client
}

// NewEshotEndpoint creates a new EshotEndpoint.
func NewEshotEndpoint(client *client.Client) *EshotEndpoint {
	return &EshotEndpoint{Client: client}
}

// GetHatlar fetches the list of ESHOT bus lines (CSV).
func (e *EshotEndpoint) GetHatlar(ctx context.Context) ([]EshotHat, error) {
	return fetchCSV(ctx, e.Client, "https://openfiles.izmir.bel.tr/211488/docs/eshot-otobus-hatlari.csv", ';', func(r *csvRow) EshotHat {
		return EshotHat{
			HatNo:            r.int("HAT_NO"),
			HatAdi:           r.str("HAT_ADI"),
			GuzergahAciklama: r.str("GUZERGAH_ACIKLAMA"),
			Aciklama:         r.str("ACIKLAMA"),
			HatBaslangic:     r.str("HAT_BASLANGIC"),
			HatBitis:         r.str("HAT_BITIS"),
		}
	})
}

// GetDuragaYaklasanOtobusList fetches approaching buses to a specific stop.
func (e *EshotEndpoint) GetDuragaYaklasanOtobusList(ctx context.Context, durakId int) ([]YaklasanOtobus, error) {
	path := fmt.Sprintf("iztek/duragayaklasanotobusler/%d", durakId)
	return client.Get[[]YaklasanOtobus](ctx, e.Client, path)
}

// GetHattinYaklasanOtobusleri fetches approaching buses of a specific line to a specific stop.
func (e *EshotEndpoint) GetHattinYaklasanOtobusleri(ctx context.Context, hatId, durakId int) ([]YaklasanOtobus, error) {
	path := fmt.Sprintf("iztek/hattinyaklasanotobusleri/%d/%d", hatId, durakId)
	return client.Get[[]YaklasanOtobus](ctx, e.Client, path)
}

// GetHatOtobusKonumlari fetches the current locations of buses for a given line.
func (e *EshotEndpoint) GetHatOtobusKonumlari(ctx context.Context, hatId int) (*HatOtobusKonumlariResponse, error) {
	path := fmt.Sprintf("iztek/hatotobuskonumlari/%d", hatId)
	return client.Get[*HatOtobusKonumlariResponse](ctx, e.Client, path)
}

// GetYakinDurakList fetches the stops nearest to a WGS 84 point, closest first.
// enlem is the latitude and boylam the longitude.
func (e *EshotEndpoint) GetYakinDurakList(ctx context.Context, enlem, boylam float64) ([]EshotYakinDurak, error) {
	if math.IsNaN(enlem) || math.IsNaN(boylam) || enlem < -90 || enlem > 90 || boylam < -180 || boylam > 180 {
		return nil, fmt.Errorf("eshot: invalid coordinates enlem=%v boylam=%v", enlem, boylam)
	}
	// The service takes x as longitude and y as latitude, and answers 404
	// unless both coordinate systems are given.
	q := url.Values{}
	q.Set("x", strconv.FormatFloat(boylam, 'f', -1, 64))
	q.Set("y", strconv.FormatFloat(enlem, 'f', -1, 64))
	q.Set("inCoordSys", "EPSG:4326")
	q.Set("outCoordSys", "EPSG:4326")
	return client.Get[[]EshotYakinDurak](ctx, e.Client, "ibb/cbs/noktayayakinduraklar?"+q.Encode())
}

// CSV sources of ESHOT bus data.
const (
	eshotHareketSaatleriCSV = "https://openfiles.izmir.bel.tr/211488/docs/eshot-otobus-hareketsaatleri.csv"
	eshotDuraklarCSV        = "https://openfiles.izmir.bel.tr/211488/docs/eshot-otobus-duraklari.csv"
	eshotHatGuzergahCSV     = "https://openfiles.izmir.bel.tr/211488/docs/eshot-otobus-hat-guzergahlari.csv"
	eshotBaglantiHatCSV     = "https://openfiles.izmir.bel.tr/211488/docs/eshot-otobus-baglantili-hatlar.csv"
)

// EshotHareketSaati is one scheduled departure pair of a bus line.
type EshotHareketSaati struct {
	HatNo                 int
	TarifeID              int
	GidisSaati            string
	DonusSaati            string
	Sira                  int
	GidisEngelliDestegi   bool
	DonusEngelliDestegi   bool
	BisikletliGidis       bool
	BisikletliDonus       bool
	GidisElektrikliOtobus bool
	DonusElektrikliOtobus bool
}

// EshotDurak is a bus stop from the stop list.
type EshotDurak struct {
	DurakID  int
	DurakAdi string
	Enlem    float64
	Boylam   float64
	// DuraktanGecenHatlar lists line numbers joined by "-", such as "29-30".
	DuraktanGecenHatlar string
}

// EshotHatGuzergah is one point of a bus line route.
type EshotHatGuzergah struct {
	HatNo int
	// Yon is 1 for the outbound and 2 for the return direction.
	Yon    int
	Boylam float64
	Enlem  float64
}

// EshotBaglantiHat is a bus line that connects to another mode of transport.
type EshotBaglantiHat struct {
	// BaglantiTipID is 1 metro, 2 İZBAN, 3 ferry, 4 airport, 5 bus terminal.
	BaglantiTipID    int
	HatNo            int
	HatAdi           string
	GuzergahAciklama string
	Aciklama         string
	HatBaslangic     string
	HatBitis         string
	// GidisCalismaSaati is a range such as "06:00 - 23:00".
	GidisCalismaSaati string
	DonusCalismaSaati string
}

// GetHareketSaatleri fetches the scheduled departures of all bus lines (CSV,
// about 5 MB).
func (e *EshotEndpoint) GetHareketSaatleri(ctx context.Context) ([]EshotHareketSaati, error) {
	return fetchCSV(ctx, e.Client, eshotHareketSaatleriCSV, ';', eshotHareketSaati)
}

// AllHareketSaatleri yields the scheduled departures of GetHareketSaatleri one
// at a time, without loading the whole file. Stop the loop early to close the download.
func (e *EshotEndpoint) AllHareketSaatleri(ctx context.Context) iter.Seq2[EshotHareketSaati, error] {
	return streamCSV(ctx, e.Client, eshotHareketSaatleriCSV, ';', eshotHareketSaati)
}

func eshotHareketSaati(r *csvRow) EshotHareketSaati {
	return EshotHareketSaati{
		HatNo:                 r.int("HAT_NO"),
		TarifeID:              r.int("TARIFE_ID"),
		GidisSaati:            r.str("GIDIS_SAATI"),
		DonusSaati:            r.str("DONUS_SAATI"),
		Sira:                  r.int("SIRA"),
		GidisEngelliDestegi:   r.bool("GIDIS_ENGELLI_DESTEGI"),
		DonusEngelliDestegi:   r.bool("DONUS_ENGELLI_DESTEGI"),
		BisikletliGidis:       r.bool("BISIKLETLI_GIDIS"),
		BisikletliDonus:       r.bool("BISIKLETLI_DONUS"),
		GidisElektrikliOtobus: r.bool("GIDIS_ELEKTRIKLI_OTOBUS"),
		DonusElektrikliOtobus: r.bool("DONUS_ELEKTRIKLI_OTOBUS"),
	}
}

// GetDuraklar fetches all bus stops (CSV).
func (e *EshotEndpoint) GetDuraklar(ctx context.Context) ([]EshotDurak, error) {
	return fetchCSV(ctx, e.Client, eshotDuraklarCSV, ';', func(r *csvRow) EshotDurak {
		return EshotDurak{
			DurakID:             r.int("DURAK_ID"),
			DurakAdi:            r.str("DURAK_ADI"),
			Enlem:               r.float("ENLEM"),
			Boylam:              r.float("BOYLAM"),
			DuraktanGecenHatlar: r.str("DURAKTAN_GECEN_HATLAR"),
		}
	})
}

// GetHatGuzergahlari fetches the route points of all bus lines (CSV, about
// 13 MB and 570,000 rows).
func (e *EshotEndpoint) GetHatGuzergahlari(ctx context.Context) ([]EshotHatGuzergah, error) {
	return fetchCSV(ctx, e.Client, eshotHatGuzergahCSV, ';', eshotHatGuzergah)
}

// AllHatGuzergahlari yields the route points of GetHatGuzergahlari one at a
// time, without loading the 570,000 rows into memory. Stop the loop early to close the download.
func (e *EshotEndpoint) AllHatGuzergahlari(ctx context.Context) iter.Seq2[EshotHatGuzergah, error] {
	return streamCSV(ctx, e.Client, eshotHatGuzergahCSV, ';', eshotHatGuzergah)
}

func eshotHatGuzergah(r *csvRow) EshotHatGuzergah {
	return EshotHatGuzergah{
		HatNo:  r.int("HAT_NO"),
		Yon:    r.int("YON"),
		Boylam: r.float("BOYLAM"),
		Enlem:  r.float("ENLEM"),
	}
}

// GetBaglantiHatlari fetches bus lines that connect to metro, İZBAN, ferries,
// the airport or the bus terminal (CSV).
func (e *EshotEndpoint) GetBaglantiHatlari(ctx context.Context) ([]EshotBaglantiHat, error) {
	return fetchCSV(ctx, e.Client, eshotBaglantiHatCSV, ';', func(r *csvRow) EshotBaglantiHat {
		return EshotBaglantiHat{
			BaglantiTipID:     r.int("BAGLANTI_TIP_ID"),
			HatNo:             r.int("HAT_NO"),
			HatAdi:            r.str("HAT_ADI"),
			GuzergahAciklama:  r.str("GUZERGAH_ACIKLAMA"),
			Aciklama:          r.str("ACIKLAMA"),
			HatBaslangic:      r.str("HAT_BASLANGIC"),
			HatBitis:          r.str("HAT_BITIS"),
			GidisCalismaSaati: r.str("GIDIS_CALISMA_SAATI"),
			DonusCalismaSaati: r.str("DONUS_CALISMA_SAATI"),
		}
	})
}
