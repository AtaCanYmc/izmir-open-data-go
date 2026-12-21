package endpoints

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

type TramvayHatti struct {
	HatId        int    `json:"HatId"`
	Adi          string `json:"Adi"`
	Aciklama     string `json:"Aciklama"`
	HatBaslangic string `json:"HatBaslangic"`
	HatBitis     string `json:"HatBitis"`
}

type TramvayIstasyonu struct {
	IstasyonId int     `json:"IstasyonId"`
	Adi        string  `json:"Adi"`
	Enlem      float64 `json:"Enlem"`
	Boylam     float64 `json:"Boylam"`
}

// TramvaySeferSikligi is one service-frequency band of a tram line.
type TramvaySeferSikligi struct {
	Sira           int    `json:"Sira"`
	BaslangicSaati string `json:"BaslangicSaati"`
	BitisSaati     string `json:"BitisSaati"`
	// Aralik is the headway in minutes. The API sends fractional values such as 7.5.
	Aralik   float64 `json:"Aralik"`
	TarifeId int     `json:"TarifeId"`
	SeferId  int     `json:"SeferId"`
}

// TramvaySefer is one trip band returned by GetSeferList.
type TramvaySefer struct {
	BaslangicSaati string `json:"BaslangicSaati"`
	BitisSaati     string `json:"BitisSaati"`
	// Aralik is the headway in minutes and may be fractional.
	Aralik float64 `json:"Aralik"`
}

type TramvayPlanlananiSefer struct {
	Yil                              int
	Ay                               int
	IzmirMetrosu                     int
	KarsiyakaTramvayiVeCigliTramvayi int
	KonakTramvayi                    int
}

type TramvayDurakMesafesi struct {
	IstasyonId     string
	IstasyonAdi    string
	IstasyonSirasi string
	Mesafe         string
}

type TramvayEndpoint struct {
	Client *client.Client
}

func NewTramvayEndpoint(client *client.Client) *TramvayEndpoint {
	return &TramvayEndpoint{Client: client}
}

func (e *TramvayEndpoint) GetHatList(ctx context.Context) ([]TramvayHatti, error) {
	return client.Get[[]TramvayHatti](ctx, e.Client, "tramvay/hatlar")
}

// GetSeferList fetches tram trips from tramvay/seferler.
//
// Deprecated: the upstream service now rejects this route without a trip ID
// ("Lutfen gecerli parametre giriniz.") and no replacement list route is
// known. Use GetSeferSiklikList with a line ID instead.
func (e *TramvayEndpoint) GetSeferList(ctx context.Context) ([]TramvaySefer, error) {
	return client.Get[[]TramvaySefer](ctx, e.Client, "tramvay/seferler")
}

func (e *TramvayEndpoint) GetIstasyonList(ctx context.Context, seferId int) ([]TramvayIstasyonu, error) {
	path := fmt.Sprintf("tramvay/istasyonlar/%d", seferId)
	return client.Get[[]TramvayIstasyonu](ctx, e.Client, path)
}

func (e *TramvayEndpoint) GetSeferSiklikList(ctx context.Context, seferId int) ([]TramvaySeferSikligi, error) {
	path := fmt.Sprintf("tramvay/seferler/%d", seferId)
	return client.Get[[]TramvaySeferSikligi](ctx, e.Client, path)
}

// TramvayPlanlananSefer is one monthly planned trip count row from
// planlanan_sefer_sayilari.csv.
type TramvayPlanlananSefer struct {
	Yil                      int
	Ay                       int
	IzmirMetrosu             int
	KarsiyakaVeCigliTramvayi int
	KonakTramvayi            int
}

const tramvayPlanlananSeferCSV = "https://acikveri.bizizmir.com/dataset/ace45290-413e-4786-82e4-d23fd56591b1/resource/2fc4d0cf-9628-43b7-95d3-df5742a95f02/download/planlanan_sefer_sayilari.csv"

func (e *TramvayEndpoint) GetPlanlananiSeferSayilari(ctx context.Context) ([]map[string]string, error) {
	return client.GetCSV(ctx, e.Client, tramvayPlanlananSeferCSV, ';')
}

// GetPlanlananSeferSayilariTyped fetches monthly planned trip counts (CSV) into
// typed TramvayPlanlananSefer structs.
func (e *TramvayEndpoint) GetPlanlananSeferSayilariTyped(ctx context.Context) ([]TramvayPlanlananSefer, error) {
	rows, err := client.GetCSV(ctx, e.Client, tramvayPlanlananSeferCSV, ';')
	if err != nil {
		return nil, err
	}
	out := make([]TramvayPlanlananSefer, 0, len(rows))
	parseCol := func(m map[string]string, col string, rowNum int) (int, error) {
		v, ok := m[col]
		if !ok {
			return 0, fmt.Errorf("row %d: missing column %q", rowNum, col)
		}
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("row %d column %q: %w", rowNum, col, err)
		}
		return n, nil
	}
	for i, m := range rows {
		rowNum := i + 1
		yil, err := parseCol(m, "YIL", rowNum)
		if err != nil {
			return nil, err
		}
		ay, err := parseCol(m, "AY", rowNum)
		if err != nil {
			return nil, err
		}
		metro, err := parseCol(m, "IZMIR_METROSU", rowNum)
		if err != nil {
			return nil, err
		}
		konak, err := parseCol(m, "KONAK_TRAMVAYI", rowNum)
		if err != nil {
			return nil, err
		}
		karsiyaka := 0
		for k, v := range m {
			if strings.HasPrefix(strings.ToUpper(k), "KARSIYAKA_TRAMVAYI") {
				if strings.TrimSpace(v) != "" {
					n, err := strconv.Atoi(strings.TrimSpace(v))
					if err != nil {
						return nil, fmt.Errorf("row %d column %q: %w", rowNum, k, err)
					}
					karsiyaka = n
				}
				break
			}
		}
		out = append(out, TramvayPlanlananSefer{
			Yil:                      yil,
			Ay:                       ay,
			IzmirMetrosu:             metro,
			KarsiyakaVeCigliTramvayi: karsiyaka,
			KonakTramvayi:            konak,
		})
	}
	return out, nil
}

func (e *TramvayEndpoint) GetDurakMesafeleri(ctx context.Context, hat string) ([]TramvayDurakMesafesi, error) {
	// The Çiğli file is comma-delimited, the others use semicolons.
	sources := map[string]struct {
		url   string
		delim rune
	}{
		"karsiyaka": {"https://acikveri.bizizmir.com/dataset/b43d973e-8b98-4572-a944-dc39373ab7cb/resource/45d03ae3-f928-441f-bed3-e26c5edd9f42/download/tramvay-karsiyaka-durak-mesafeleri.csv", ';'},
		"konak-sag": {"https://acikveri.bizizmir.com/dataset/b43d973e-8b98-4572-a944-dc39373ab7cb/resource/32930780-fd3a-4b9d-a1b5-a299440a1d6c/download/tramvay-konak-durak-mesafeleri-sag.csv", ';'},
		"konak-sol": {"https://acikveri.bizizmir.com/dataset/b43d973e-8b98-4572-a944-dc39373ab7cb/resource/33480acc-873b-43e5-aa3d-2bd6d5fb2134/download/tramvay-konak-durak-mesafeleri-sol.csv", ';'},
		"cigili":    {"https://acikveri.bizizmir.com/dataset/b43d973e-8b98-4572-a944-dc39373ab7cb/resource/b29426e4-39ae-4b89-8bbd-be6104161fb7/download/tramvay-cigili-durak-mesafeleri.csv", ','},
	}

	src, ok := sources[hat]
	if !ok {
		return nil, fmt.Errorf("invalid hat type")
	}

	return fetchCSV(ctx, e.Client, src.url, src.delim, func(r *csvRow) TramvayDurakMesafesi {
		return TramvayDurakMesafesi{
			IstasyonId:     r.str("ISTASYON_ID"),
			IstasyonAdi:    r.str("ISTASYON_ADI"),
			IstasyonSirasi: r.str("ISTASYON_SIRASI"),
			Mesafe:         r.str("MESAFE"),
		}
	})
}
