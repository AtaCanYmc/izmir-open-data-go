package endpoints

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// SuUretimi represents water production distribution.
type SuUretimi struct {
	UretimKaynagi string  `json:"UretimKaynagi"`
	UretimMiktari float64 `json:"UretimMiktari"`
	Yil           int     `json:"Yil"`
	Ay            int     `json:"Ay"`
}

// BarajKuyuUretim represents water production for a specific dam or well.
type BarajKuyuUretim struct {
	TurAdi        string  `json:"TurAdi"`
	BarajKuyuAdi  string  `json:"BarajKuyuAdi"`
	BarajKuyuId   int     `json:"BarajKuyuId"`
	UretimMiktari float64 `json:"UretimMiktari"`
}

// GunlukUretimResponse represents daily water production response.
type GunlukUretimResponse struct {
	UretimTarihi        string            `json:"UretimTarihi"`
	BarajKuyuUretimleri []BarajKuyuUretim `json:"BarajKuyuUretimleri"`
}

// CevreIlceNoktaAnalizi is one measured parameter at a district sampling point.
type CevreIlceNoktaAnalizi struct {
	ParametreAdi    string `json:"ParametreAdi"`
	ParametreDegeri string `json:"ParametreDegeri"`
	Birim           string `json:"Birim"`
	Sira            int    `json:"Sira"`
	Standart        string `json:"Standart"`
}

// CevreIlceAnalizNoktasi is a water sampling point in a district.
type CevreIlceAnalizNoktasi struct {
	Adres           string                  `json:"Adres"`
	NoktaKodu       string                  `json:"NoktaKodu"`
	NoktaAnalizleri []CevreIlceNoktaAnalizi `json:"NoktaAnalizleri"`
}

// CevreIlceAnalizi holds the water analysis results of one outer district.
type CevreIlceAnalizi struct {
	IlceAdi      string                   `json:"IlceAdi"`
	IlceKodu     int                      `json:"IlceKodu"`
	AnalizTarihi *string                  `json:"AnalizTarihi"`
	Noktalar     []CevreIlceAnalizNoktasi `json:"Noktalar"`
}

// IzsuSube is an İZSU branch office. Coordinates are sent as strings.
type IzsuSube struct {
	AktifMi        bool   `json:"AktifMi"`
	SubeAdi        string `json:"SubeAdi"`
	SubeAdresi     string `json:"SubeAdresi"`
	SubeTelefon    string `json:"SubeTelefon"`
	Enlem          string `json:"ENLEM"`
	Boylam         string `json:"BOYLAM"`
	IletisimDurumu bool   `json:"IletisimDurumu"`
}

// IzsuVezne is an İZSU payment desk. Mobile desks may have no address or
// coordinates.
type IzsuVezne struct {
	VezneAdi    string  `json:"VezneAdi"`
	VezneAdresi *string `json:"VezneAdresi"`
	Enlem       *string `json:"ENLEM"`
	Boylam      *string `json:"BOYLAM"`
	AktifMi     bool    `json:"AktifMi"`
	Bolge       string  `json:"Bolge"`
}

// IzsuAPIResponse is the envelope of the Open Data API İZSU services.
type IzsuAPIResponse[T any] struct {
	Data         T       `json:"data"`
	StatusCode   int     `json:"statusCode"`
	OK           bool    `json:"ok"`
	ErrorMessage *string `json:"errorMessage"`
}

// IzsuTesisReferansi names a facility or analysis item by ID.
type IzsuTesisReferansi struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

// IzsuTesis is a dam, well or treatment facility with its capacities. Its ID
// is the facility ID that the water quality methods take.
type IzsuTesis struct {
	ID                   string  `json:"id"`
	Name                 *string `json:"name"`
	Index                int     `json:"index"`
	ShortDescription     *string `json:"shortDescription"`
	LongDescription      *string `json:"longDescription"`
	DamWellFacilityType  int     `json:"damWellFacilityType"`
	MaximumWaterCapacity float64 `json:"maximumWaterCapacity"`
	MinimumWaterCapacity float64 `json:"minimumWaterCapacity"`
	MaximumWaterLevel    float64 `json:"maximumWaterLevel"`
	MinimumWaterLevel    float64 `json:"minimumWaterLevel"`
	UsableWaterCapacity  float64 `json:"usableWaterCapacity"`
	ShowAnalysisStatus   bool    `json:"showAnalysisStatus"`
	ShowWaterStatus      bool    `json:"showWaterStatus"`
	ShowProduction       bool    `json:"showProduction"`
	EntityStatus         *int    `json:"entityStatus"`
	Lang                 *int    `json:"lang"`
}

// IzsuBarajDurumu is the water status of one dam on one day.
type IzsuBarajDurumu struct {
	ID   string  `json:"id"`
	Date *string `json:"date"`
	// WaterStatus is the stored water in m³.
	WaterStatus       float64 `json:"waterStatus"`
	UsableWaterStatus float64 `json:"usableWaterStatus"`
	// OccupancyRate is a percentage.
	OccupancyRate float64 `json:"occupancyRate"`
	// WaterLevel is in meters.
	WaterLevel      float64            `json:"waterLevel"`
	DamWellFacility IzsuTesisReferansi `json:"damWellFacility"`
}

// IzsuBarajDurumuResponse is the response of GetBarajSuDurumu.
type IzsuBarajDurumuResponse struct {
	IzsuAPIResponse[[]IzsuBarajDurumu]
	// Date is the day the data belongs to, when one day was returned.
	Date *string `json:"date"`
}

// IzsuBarajSuDurumuOptions selects the days GetBarajSuDurumu returns. Set at
// most one field; with neither, the latest day is returned.
type IzsuBarajSuDurumuOptions struct {
	// Tarih selects one day.
	Tarih time.Time
	// Yil selects every day of a year.
	Yil int
}

// IzsuKaliteKaydi is one measured parameter of a water quality report.
// Values keep the source notation, such as "0,578" or "<0,5".
type IzsuKaliteKaydi struct {
	ID                            string              `json:"id"`
	AnalysisDate                  *string             `json:"analysisDate"`
	RawWater                      *string             `json:"rawWater"`
	TreatedWater                  *string             `json:"treatedWater"`
	Regulasyon                    *string             `json:"regulasyon"`
	DamWellFacility               *IzsuTesisReferansi `json:"damWellFacility"`
	WaterQualityAnalysisParameter *IzsuTesisReferansi `json:"waterQualityAnalysisParameter"`
}

// IzsuKaliteParametresi is one parameter in a grouped quality report.
type IzsuKaliteParametresi struct {
	WaterQualityAnalysisParameter *IzsuTesisReferansi `json:"waterQualityAnalysisParameter"`
	RawWater                      *string             `json:"rawWater"`
	TreatedWater                  *string             `json:"treatedWater"`
	Regulasyon                    *string             `json:"regulasyon"`
	Unit                          *string             `json:"unit"`
	Standart                      *string             `json:"standart"`
}

// IzsuKaliteGrubu is the parameters of one analysis type.
type IzsuKaliteGrubu struct {
	WaterQualityAnalysisType *IzsuTesisReferansi     `json:"waterQualityAnalysisType"`
	Parameters               []IzsuKaliteParametresi `json:"parameters"`
}

// IzsuGrupluKaliteRaporu is a water quality report grouped by analysis type.
type IzsuGrupluKaliteRaporu struct {
	AnalysisDate    *string             `json:"analysisDate"`
	DamWellFacility *IzsuTesisReferansi `json:"damWellFacility"`
	Types           []IzsuKaliteGrubu   `json:"types"`
}

// IzsuKaliteResponse is the response of the water quality methods.
type IzsuKaliteResponse[T any] struct {
	IzsuAPIResponse[T]
	AnalysisDate *string `json:"analysisDate"`
}

// IzsuAskidaFatura is a district and neighbourhood total of bills paid in
// the suspended bill campaign.
type IzsuAskidaFatura struct {
	FaturaAdet    *int     `json:"faturaAdet"`
	Ilce          *string  `json:"ilce"`
	Mahalle       *string  `json:"mahalle"`
	Tutar         *float64 `json:"tutar"`
	KapanmaTarihi *string  `json:"kapanmaTarihi"`
}

// IzsuTarife is a water or wastewater tariff tier from the Open Data API.
type IzsuTarife struct {
	BarajMetrekup string  `json:"barajMetrekup"`
	SuFiyat       float64 `json:"suFiyat"`
	AboneTipi     string  `json:"aboneTipi"`
	AtiksuFiyat   float64 `json:"atiksuFiyat"`
	Tur           string  `json:"tur"`
	GecTarih      string  `json:"gecTarih"`
}

// IzsuAboneSayisi is the subscriber count for a district and subscriber type.
type IzsuAboneSayisi struct {
	Yil          int    `json:"yil"`
	AboneTipiAdi string `json:"aboneTipiAdi"`
	IlceAdi      string `json:"ilceAdi"`
	AboneSayisi  int    `json:"aboneSayisi"`
}

// IzsuSuKaybi is one district row from the annual water loss report (CSV).
type IzsuSuKaybi struct {
	Yil                           int
	Ilce                          string
	TeminServisBaglantisiKayip    float64
	FizikiKayiplar                float64
	IzinliTuketim                 float64
	FaturalanmayanIzinliTuketim   float64
	GelirGetirmeyenSuMiktari      float64
	FaturalananOlculmeyenKullanim float64
	FaturalanmayanOlculmeyenKul   float64
	SayaclardakiOlcumHatasi       float64
	SistemeGirenSuMiktari         float64
	FaturalananOlculenKullanim    float64
	IdariKayiplar                 float64
	IzinsizTuketim                float64
	FaturalananIzinliSuTuketimi   float64
	FaturalanmayanOlculenKullanim float64
	GelirGetirenSuMiktari         float64
	DepolardaMeydanaGelenKacak    float64
	SuKayiplari                   float64
}

const izsuSuKayiplariCSV = "https://acikveri.bizizmir.com/dataset/3e30b1dd-af1b-4022-8746-87ef90c73b3c/resource/0c70a23a-b293-4906-a348-2cbd5be65d86/download/su-kayiplari-2019.csv"

// IzsuODataPage is one page of an OData list. Count is the total number of
// records before paging.
type IzsuODataPage[T any] struct {
	Count int `json:"@odata.count"`
	Value []T `json:"value"`
}

// IzsuODataOptions pages and filters an OData list.
type IzsuODataOptions struct {
	// Limit is the page size, 1 to 10000; zero means 100.
	Limit int
	// Offset is how many records to skip.
	Offset int
	// Filter is an OData $filter expression, such as "ilce eq 'KONAK'".
	Filter string
	// OrderBy is an OData $orderby expression, such as "kapanmaTarihi desc".
	OrderBy string
}

// BarajSuDurumu represents the status of dams.
type BarajSuDurumu struct {
	SuDurumu                  float64  `json:"SuDurumu"`
	BarajKuyuAdi              string   `json:"BarajKuyuAdi"`
	SuYuksekligi              float64  `json:"SuYuksekligi"`
	KullanilabilirGolSuHacmi  float64  `json:"KullanılabilirGolSuHacmi"`
	Boylam                    *float64 `json:"Boylam"`
	TuketilebilirSuKapasitesi float64  `json:"TuketilebilirSuKapasitesi"`
	MaksimumSuKapasitesi      float64  `json:"MaksimumSuKapasitesi"`
	BarajSuDurumuGosterimi    *string  `json:"BarajSuDurumuGosterimi"`
	MinimumSuYuksekligi       float64  `json:"MinimumSuYuksekligi"`
	DolulukOrani              float64  `json:"DolulukOrani"`
	DurumTarihi               string   `json:"DurumTarihi"`
	MinimumSuKapasitesi       float64  `json:"MinimumSuKapasitesi"`
	Enlem                     *float64 `json:"Enlem"`
	BarajKuyuId               int      `json:"BarajKuyuId"`
	MaksimumSuYuksekligi      float64  `json:"MaksimumSuYuksekligi"`
}

// IzsuEndpoint contains IZSU related API methods.
type IzsuEndpoint struct {
	Client *client.Client
}

// NewIzsuEndpoint creates a new IzsuEndpoint.
func NewIzsuEndpoint(client *client.Client) *IzsuEndpoint {
	return &IzsuEndpoint{Client: client}
}

// GetSuUretimiDagilimi fetches water production distribution by months and sources.
func (e *IzsuEndpoint) GetSuUretimiDagilimi(ctx context.Context) ([]SuUretimi, error) {
	return client.Get[[]SuUretimi](ctx, e.Client, "izsu/suuretiminindagilimi")
}

// GetGunlukSuUretimi fetches daily water production amounts.
func (e *IzsuEndpoint) GetGunlukSuUretimi(ctx context.Context) (*GunlukUretimResponse, error) {
	return client.Get[*GunlukUretimResponse](ctx, e.Client, "izsu/gunluksuuretimi")
}

// GetBarajDolulukOranlari fetches the occupancy rates of dams.
//
// Deprecated: izsu/barajdurum answers 410 Gone. Use GetBarajSuDurumu.
func (e *IzsuEndpoint) GetBarajDolulukOranlari(ctx context.Context) ([]BarajSuDurumu, error) {
	return client.Get[[]BarajSuDurumu](ctx, e.Client, "izsu/barajdurum")
}

// GetSuUretimiDagilimiByYil fetches the water production distribution of one year.
func (e *IzsuEndpoint) GetSuUretimiDagilimiByYil(ctx context.Context, yil int) ([]SuUretimi, error) {
	if yil < 1000 || yil > 9999 {
		return nil, fmt.Errorf("izsu: yil must be a four-digit year, got %d", yil)
	}
	return client.Get[[]SuUretimi](ctx, e.Client, "izsu/suuretiminindagilimi/"+strconv.Itoa(yil))
}

// GetCevreIlceSuAnalizi fetches water analysis results of the outer districts.
func (e *IzsuEndpoint) GetCevreIlceSuAnalizi(ctx context.Context) ([]CevreIlceAnalizi, error) {
	return client.Get[[]CevreIlceAnalizi](ctx, e.Client, "izsu/cevreilcesuanalizleri")
}

// GetSubeList fetches İZSU branch offices.
func (e *IzsuEndpoint) GetSubeList(ctx context.Context) ([]IzsuSube, error) {
	return client.Get[[]IzsuSube](ctx, e.Client, "izsu/subeler")
}

// GetVezneList fetches İZSU payment desks.
func (e *IzsuEndpoint) GetVezneList(ctx context.Context) ([]IzsuVezne, error) {
	return client.Get[[]IzsuVezne](ctx, e.Client, "izsu/vezneler")
}

// GetBarajTesisleri fetches dams, wells and facilities with their
// capacities, from the Open Data API. Their IDs are the facility IDs that
// GetSuKaliteRaporu takes.
func (e *IzsuEndpoint) GetBarajTesisleri(ctx context.Context) (*IzsuAPIResponse[[]IzsuTesis], error) {
	return client.GetOpenData[*IzsuAPIResponse[[]IzsuTesis]](ctx, e.Client, "AcikVeriIzsuApi/DamWellFacility", nil)
}

// GetBarajSuDurumu fetches dam water volume, occupancy and level from the
// Open Data API: the latest day by default, one day with opts.Tarih, or a
// whole year with opts.Yil.
func (e *IzsuEndpoint) GetBarajSuDurumu(ctx context.Context, opts IzsuBarajSuDurumuOptions) (*IzsuBarajDurumuResponse, error) {
	if !opts.Tarih.IsZero() && opts.Yil != 0 {
		return nil, fmt.Errorf("izsu: set Tarih or Yil, not both")
	}
	params := map[string]string{}
	if !opts.Tarih.IsZero() {
		params["date"] = opts.Tarih.Format(time.DateOnly)
	}
	if opts.Yil != 0 {
		if opts.Yil < 1000 || opts.Yil > 9999 {
			return nil, fmt.Errorf("izsu: Yil must be a four-digit year, got %d", opts.Yil)
		}
		params["year"] = strconv.Itoa(opts.Yil)
	}
	return client.GetOpenData[*IzsuBarajDurumuResponse](ctx, e.Client, "AcikVeriIzsuApi/DamWaterStatus", params)
}

// GetSuKaliteRaporu fetches the water quality results of a facility, from
// GetBarajTesisleri. A zero analysisDate returns the latest analysis.
func (e *IzsuEndpoint) GetSuKaliteRaporu(ctx context.Context, facilityID string, analysisDate time.Time) (*IzsuKaliteResponse[[]IzsuKaliteKaydi], error) {
	params, err := izsuAnalysisParams(facilityID, analysisDate)
	if err != nil {
		return nil, err
	}
	return client.GetOpenData[*IzsuKaliteResponse[[]IzsuKaliteKaydi]](ctx, e.Client, "AcikVeriIzsuApi/WaterQualityAnalysisReport", params)
}

// GetSuKaliteRaporuGruplu is GetSuKaliteRaporu with results grouped by
// analysis type, including units and standards.
func (e *IzsuEndpoint) GetSuKaliteRaporuGruplu(ctx context.Context, facilityID string, analysisDate time.Time) (*IzsuKaliteResponse[*IzsuGrupluKaliteRaporu], error) {
	params, err := izsuAnalysisParams(facilityID, analysisDate)
	if err != nil {
		return nil, err
	}
	return client.GetOpenData[*IzsuKaliteResponse[*IzsuGrupluKaliteRaporu]](ctx, e.Client, "AcikVeriIzsuApi/WaterQualityAnalysisReport/WithTypeList", params)
}

// GetAskidaFaturaListesi fetches one page of suspended bill campaign totals.
func (e *IzsuEndpoint) GetAskidaFaturaListesi(ctx context.Context, opts IzsuODataOptions) (*IzsuODataPage[IzsuAskidaFatura], error) {
	limit := opts.Limit
	if limit == 0 {
		limit = 100
	}
	if limit < 1 || limit > 10000 {
		return nil, fmt.Errorf("izsu: Limit must be 1 to 10000, got %d", opts.Limit)
	}
	if opts.Offset < 0 {
		return nil, fmt.Errorf("izsu: Offset must not be negative, got %d", opts.Offset)
	}
	params := map[string]string{
		"$top":     strconv.Itoa(limit),
		"$skip":    strconv.Itoa(opts.Offset),
		"$count":   "true",
		"$filter":  opts.Filter,
		"$orderby": opts.OrderBy,
	}
	return client.GetOpenData[*IzsuODataPage[IzsuAskidaFatura]](ctx, e.Client, "AcikVeriIzsu/askida-fatura-listesi", params)
}

// GetTarifeListesi fetches the water and wastewater tariff list from the Open Data API.
func (e *IzsuEndpoint) GetTarifeListesi(ctx context.Context) ([]IzsuTarife, error) {
	return client.GetOpenData[[]IzsuTarife](ctx, e.Client, "AcikVeriIzsu/tarife-listesi", nil)
}

// GetAboneSayilari fetches subscriber counts by district and type for a given year and month.
func (e *IzsuEndpoint) GetAboneSayilari(ctx context.Context, yil, ay int) ([]IzsuAboneSayisi, error) {
	if yil < 1000 || yil > 9999 {
		return nil, fmt.Errorf("izsu: yil must be a four-digit year, got %d", yil)
	}
	if ay < 1 || ay > 12 {
		return nil, fmt.Errorf("izsu: ay must be 1 to 12, got %d", ay)
	}
	path := fmt.Sprintf("AcikVeriIzsu/yillik-abone-sayilari/%04d/%02d", yil, ay)
	return client.GetOpenData[[]IzsuAboneSayisi](ctx, e.Client, path, nil)
}

// GetSuKayiplari fetches the annual district water loss report (CSV).
func (e *IzsuEndpoint) GetSuKayiplari(ctx context.Context) ([]IzsuSuKaybi, error) {
	return fetchCSV(ctx, e.Client, izsuSuKayiplariCSV, ';', func(r *csvRow) IzsuSuKaybi {
		return IzsuSuKaybi{
			Yil:                           r.int("YIL"),
			Ilce:                          r.str("ILCE"),
			TeminServisBaglantisiKayip:    r.float("TEMIN_SERVIS_BAGLANTISI_KAYIP"),
			FizikiKayiplar:                r.float("FIZIKI_KAYIPLAR"),
			IzinliTuketim:                 r.float("IZINLI_TUKETIM"),
			FaturalanmayanIzinliTuketim:   r.float("FATURALANMAYAN_IZINLI_TUKETIM"),
			GelirGetirmeyenSuMiktari:      r.float("GELIR_GETIRMEYEN_SU_MIKTARI"),
			FaturalananOlculmeyenKullanim: r.float("FATURALANAN_OLCULMEYEN_KULLANIM"),
			FaturalanmayanOlculmeyenKul:   r.float("FATURALANMAYAN_OLCULMEYEN_KULLANIM"),
			SayaclardakiOlcumHatasi:       r.float("SAYACLARDAKI_OLCUM_HATASI"),
			SistemeGirenSuMiktari:         r.float("SISTEME_GIREN_SU_MIKTARI"),
			FaturalananOlculenKullanim:    r.float("FATURALANAN_OLCULEN_KULLANIM"),
			IdariKayiplar:                 r.float("IDARI_KAYIPLAR"),
			IzinsizTuketim:                r.float("IZINSIZ_TUKETIM"),
			FaturalananIzinliSuTuketimi:   r.float("FATURALANAN_IZINLI_SU_TUKETIMI"),
			FaturalanmayanOlculenKullanim: r.float("FATURALANMAYAN_OLCULEN_KULLANIM"),
			GelirGetirenSuMiktari:         r.float("GELIR_GETIREN_SU_MIKTARI"),
			DepolardaMeydanaGelenKacak:    r.float("DEPOLARDA_MEYDANA_GELEN_KACAK"),
			SuKayiplari:                   r.float("SU_KAYIPLARI"),
		}
	})
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func izsuAnalysisParams(facilityID string, analysisDate time.Time) (map[string]string, error) {
	if !uuidPattern.MatchString(facilityID) {
		return nil, fmt.Errorf("izsu: facilityID must be a UUID from GetBarajTesisleri, got %q", facilityID)
	}
	// The upstream parameter name is misspelled ("Fell").
	params := map[string]string{"damFellFacilityId": facilityID}
	if !analysisDate.IsZero() {
		params["analysisDate"] = analysisDate.Format(time.DateOnly)
	}
	return params, nil
}
