package endpoints

import (
	"context"
	"fmt"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

type VapurSeferSaati struct {
	KalkisSaati *string `json:"KalkisSaati"`
	VarisSaati  *string `json:"VarisSaati"`
}

type VapurSeferSatiri struct {
	SeferSaatleri []VapurSeferSaati `json:"seferSaatleri"`
	IptalMi       bool              `json:"IptalMi"`
	IptalAciklama string            `json:"IptalAciklama"`
	Aciklama      string            `json:"Aciklama"`
}

// VapurGun is a day of the ferry timetable, used as gunTipi and gunId.
type VapurGun struct {
	GunID int    `json:"GunId"`
	Gun   string `json:"Gun"`
}

type VapurHatti struct {
	HatAdi         string             `json:"hatAdi"`
	Iskeleler      []string           `json:"iskeleler"`
	SeferSatirlari []VapurSeferSatiri `json:"seferSatirlari"`
}

// VapurVarisYeri is a destination pier on a ferry departure.
type VapurVarisYeri struct {
	IskeleAdi string `json:"iskeleAdi"`
}

// DetayliVapurSeferi is one departure from a pier.
type DetayliVapurSeferi struct {
	ArabaliVapurSeferi bool             `json:"arabaliVapurSeferi"`
	KalkisSaati        string           `json:"KalkisSaati"`
	VarisYerleri       []VapurVarisYeri `json:"VarisYerleri"`
	Aciklama           string           `json:"Aciklama"`
	IptalMi            *bool            `json:"IptalMi"`
	IptalAciklama      *string          `json:"IptalAciklama"`
}

// GunlukVapurPlani holds the departures from one pier for a timetable day.
type GunlukVapurPlani struct {
	GunID    int                  `json:"gunId"`
	IskeleID int                  `json:"iskeleId"`
	Seferler []DetayliVapurSeferi `json:"seferler"`
}

type VapurIskele struct {
	IskeleId               int     `json:"IskeleId"`
	Adi                    string  `json:"Adi"`
	Enlem                  float64 `json:"Enlem"`
	Boylam                 float64 `json:"Boylam"`
	AktifMi                bool    `json:"AktifMi"`
	ArabaliVapurIskelesiMi bool    `json:"ArabaliVapurIskelesiMi"`
}

type VapurEndpoint struct {
	Client *client.Client
}

func NewVapurEndpoint(client *client.Client) *VapurEndpoint {
	return &VapurEndpoint{Client: client}
}

// GetHareketSaatleri fetches ferry timetables between two piers for a day
// from GetCalismaGunleri.
func (e *VapurEndpoint) GetHareketSaatleri(ctx context.Context, kalkis, varis string, gunTipi int, detay int) ([]VapurHatti, error) {
	k, err := client.PathSegment(kalkis)
	if err != nil {
		return nil, err
	}
	v, err := client.PathSegment(varis)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("izdeniz/vapursaatleri/%s/%s/%d/%d", k, v, gunTipi, detay)
	return client.Get[[]VapurHatti](ctx, e.Client, path)
}

// GetCalismaGunleri fetches the days of the ferry timetable.
func (e *VapurEndpoint) GetCalismaGunleri(ctx context.Context) ([]VapurGun, error) {
	return client.Get[[]VapurGun](ctx, e.Client, "izdeniz/gunler")
}

// GetHareketSaatleriByHat fetches a pier's daily departure plan.
// Use GetCalismaGunleri to obtain the day ID.
func (e *VapurEndpoint) GetHareketSaatleriByHat(ctx context.Context, iskeleId string, gunId int) (*GunlukVapurPlani, error) {
	id, err := client.PathSegment(iskeleId)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("izdeniz/iskelesefersaatleri/%s/%d", id, gunId)
	return client.Get[*GunlukVapurPlani](ctx, e.Client, path)
}

func (e *VapurEndpoint) GetIskeleList(ctx context.Context) ([]VapurIskele, error) {
	return client.Get[[]VapurIskele](ctx, e.Client, "izdeniz/iskeleler")
}

// VapurDetay is a typed row from the ferry vessel details CSV (vapurdetay.csv).
// Numeric-looking fields are strings because the upstream CSV uses "-" for N/A.
type VapurDetay struct {
	GemiAdi                     string
	GemiTipi                    string
	YolcuKapasitesi             string
	AracKapasitesi              string
	BisikletParkYeriKapasitesi  string
	EngelliErisimineUygunluk    string
	EngelliAsansoruSayisi       string
	ErkekTuvaletiSayisi         string
	KadinTuvaletiSayisi         string
	EngelliTuvaletiSayisi       string
	BebekBakimOdasiSayisi       string
	BufeVeyaOtomat              string
	EvcilHayvanTasimaKafesiSayi string
	WizmirnetKablosuzInternet   string
}

const vapurDetayCSV = "https://acikveri.bizizmir.com/dataset/87b38b23-4f73-4650-9d96-c72ad6ee73e3/resource/e6d7425a-694c-4f39-b452-4aade132635c/download/vapurdetay.csv"

func (e *VapurEndpoint) GetDetayList(ctx context.Context) ([]map[string]string, error) {
	return client.GetCSV(ctx, e.Client, vapurDetayCSV, ';')
}

// GetDetayListTyped fetches detailed ferry vessel information (CSV) into typed VapurDetay structs.
func (e *VapurEndpoint) GetDetayListTyped(ctx context.Context) ([]VapurDetay, error) {
	return fetchCSV(ctx, e.Client, vapurDetayCSV, ';', func(r *csvRow) VapurDetay {
		return VapurDetay{
			GemiAdi:                     r.str("GEMI_ADI"),
			GemiTipi:                    r.str("GEMI_TIPI"),
			YolcuKapasitesi:             r.str("YOLCU_KAPASITESI"),
			AracKapasitesi:              r.str("ARAC_KAPASITESI"),
			BisikletParkYeriKapasitesi:  r.str("BISIKLET_PARK_YERI_KAPASITESI"),
			EngelliErisimineUygunluk:    r.str("ENGELLI_ERISIMINE_UYGUNLUK"),
			EngelliAsansoruSayisi:       r.str("ENGELLI_ASANSORU_SAYISI"),
			ErkekTuvaletiSayisi:         r.str("ERKEK_TUVALETI_SAYISI"),
			KadinTuvaletiSayisi:         r.str("KADIN_TUVALETI_SAYISI"),
			EngelliTuvaletiSayisi:       r.str("ENGELLI_TUVALETI_SAYISI"),
			BebekBakimOdasiSayisi:       r.str("BEBEK_BAKIM_ODASI_SAYISI"),
			BufeVeyaOtomat:              r.str("BUFE_VEYA_OTOMAT"),
			EvcilHayvanTasimaKafesiSayi: r.str("EVCIL_HAYVAN_TASIMA_KAFESI_SAYISI"),
			WizmirnetKablosuzInternet:   r.str("WIZMIRNET_KABLOSUZ_INTERNET"),
		}
	})
}
