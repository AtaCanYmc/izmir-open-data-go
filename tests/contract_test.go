package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

type apiContractSpec struct {
	Version   string             `json:"version"`
	Contracts []apiContractEntry `json:"contracts"`
}

type apiContractEntry struct {
	ID             string            `json:"id"`
	Backend        string            `json:"backend"`
	Method         string            `json:"method"`
	Path           string            `json:"path"`
	Query          map[string]string `json:"query"`
	ContentType    string            `json:"contentType"`
	Fixture        string            `json:"fixture"`
	ExpectMinItems int               `json:"expectMinItems"`
}

type contractRoundTripper struct {
	t     *testing.T
	entry apiContractEntry
}

func (rt contractRoundTripper) Do(req *http.Request) (*http.Response, error) {
	if req.Method != rt.entry.Method {
		rt.t.Errorf("%s: method = %q, want %q", rt.entry.ID, req.Method, rt.entry.Method)
	}
	if req.URL.String() != rt.entry.Path {
		rt.t.Errorf("%s: url = %q, want %q", rt.entry.ID, req.URL.String(), rt.entry.Path)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{rt.entry.ContentType}},
		Body:       io.NopCloser(strings.NewReader(rt.entry.Fixture)),
		Request:    req,
	}, nil
}

func TestAPIContractV1(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "specs", "api-contract.v1.json"))
	if err != nil {
		t.Fatalf("read contract spec: %v", err)
	}
	var spec apiContractSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatalf("parse contract spec: %v", err)
	}
	if spec.Version != "1.0" || len(spec.Contracts) == 0 {
		t.Fatalf("unexpected contract spec: version=%q count=%d", spec.Version, len(spec.Contracts))
	}

	for _, entry := range spec.Contracts {
		t.Run(entry.ID, func(t *testing.T) {
			var sdk *izmir.Izmir
			if entry.Backend == "csv" {
				sdk = izmir.New(client.WithHTTPClient(contractRoundTripper{t: t, entry: entry}))
			} else {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != entry.Method {
						t.Errorf("method = %q, want %q", r.Method, entry.Method)
					}
					if r.URL.Path != entry.Path {
						t.Errorf("path = %q, want %q", r.URL.Path, entry.Path)
					}
					q := r.URL.Query()
					for k, want := range entry.Query {
						if got := q.Get(k); got != want {
							t.Errorf("query %q = %q, want %q", k, got, want)
						}
					}
					if entry.ContentType != "" {
						w.Header().Set("Content-Type", entry.ContentType)
					}
					w.Write([]byte(entry.Fixture))
				}))
				defer srv.Close()

				sdk = izmir.New(client.WithHTTPClient(srv.Client()))
				sdk.Client.BaseURL = srv.URL + "/"
				sdk.Client.OpenDataBaseURL = srv.URL + "/"
				sdk.Client.CKANBaseURL = srv.URL + "/"
			}

			gotCount, err := runContract(context.Background(), sdk, entry.ID)
			if err != nil {
				t.Fatalf("contract %s failed: %v", entry.ID, err)
			}
			if gotCount < entry.ExpectMinItems {
				t.Fatalf("contract %s returned %d items, want >= %d", entry.ID, gotCount, entry.ExpectMinItems)
			}
		})
	}
}

func runContract(ctx context.Context, sdk *izmir.Izmir, id string) (int, error) {
	switch id {
	case "afetler.getAcilDurumToplanmaAlanlari":
		res, err := sdk.Afetler.GetAcilDurumToplanmaAlanlari(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "bisim.getIstasyonList":
		res, err := sdk.Bisim.GetIstasyonList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "ckan.listPackages":
		res, err := sdk.CKAN.ListPackages(ctx, 0, 0)
		return len(res), err
	case "cografi.getAdaYarimadaList":
		res, err := sdk.Cografi.GetAdaYarimadaList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "eczaneler.getNobetciList":
		res, err := sdk.Eczaneler.GetNobetciList(ctx)
		return len(res), err
	case "egitim.getEngelliOkullariList":
		res, err := sdk.Egitim.GetEngelliOkullariList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "eshot.getYakinDurakList":
		res, err := sdk.Eshot.GetYakinDurakList(ctx, 38.4237, 27.1428)
		return len(res), err
	case "eshot.getHatHareketSaatleri":
		d := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
		res, err := sdk.Eshot.GetHatHareketSaatleri(ctx, 5, 1, d)
		return len(res), err
	case "eshot.getBaglantiTipleri.json", "eshot.getBaglantiTipleri.csv":
		res, err := sdk.Eshot.GetBaglantiTipleri(ctx)
		return len(res), err
	case "etkinlikler.getList":
		res, err := sdk.Etkinlikler.GetList(ctx)
		return len(res), err
	case "hizmet.getHizmetNoktaList":
		res, err := sdk.Hizmet.GetHizmetNoktaList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "iklim.getGununHavaKalitesi":
		res, err := sdk.Iklim.GetGununHavaKalitesi(ctx)
		return len(res), err
	case "itfaiye.getGruplar":
		res, err := sdk.Itfaiye.GetGruplar(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "izban.getIstasyonList":
		res, err := sdk.Izban.GetIstasyonList(ctx)
		return len(res), err
	case "izmirimkart.getDolumNoktalari":
		res, err := sdk.IzmirimKart.GetDolumNoktalari(ctx)
		return len(res), err
	case "izsu.getTarifeListesi":
		res, err := sdk.Izsu.GetTarifeListesi(ctx)
		return len(res), err
	case "izsu.getAboneSayilari":
		res, err := sdk.Izsu.GetAboneSayilari(ctx, 2025, 1)
		return len(res), err
	case "izsu.getSuKayiplari":
		res, err := sdk.Izsu.GetSuKayiplari(ctx)
		return len(res), err
	case "iztek.getAskidaIzmirimKartIstatistik":
		res, err := sdk.Iztek.GetAskidaIzmirimKartIstatistik(ctx)
		if err != nil || res == nil {
			return 0, err
		}
		return 1, nil
	case "izum.getAnaArterHizVeSure":
		res, err := sdk.Izum.GetAnaArterHizVeSure(ctx, endpoints.CKANDatastoreSearchOptions{})
		if err != nil {
			return 0, err
		}
		return len(res.Records), nil
	case "kamu.getBankalarList":
		res, err := sdk.Kamu.GetBankalarList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "kutuphane.getKutuphanelerList":
		res, err := sdk.Kutuphane.GetKutuphanelerList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "metro.getIstasyonList":
		res, err := sdk.Metro.GetIstasyonList(ctx)
		return len(res), err
	case "muhtarliklar.getList":
		res, err := sdk.Muhtarliklar.GetList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "otopark.getList":
		res, err := sdk.Otopark.GetList(ctx)
		return len(res), err
	case "pazarlar.getList":
		res, err := sdk.Pazarlar.GetList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "plaj.getMaviBayrakliPlajlarList":
		res, err := sdk.Plaj.GetMaviBayrakliPlajlarList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "saglik.getAcilYardimIstasyonlariList":
		res, err := sdk.Saglik.GetAcilYardimIstasyonlariList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "sosyal.getAileDayanismaMerkezleriList":
		res, err := sdk.Sosyal.GetAileDayanismaMerkezleriList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "spor.getHipodromList":
		res, err := sdk.Spor.GetHipodromList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "taksi.getDurakList":
		res, err := sdk.Taksi.GetDurakList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "tarihi.getAntikKentlerList":
		res, err := sdk.Tarihi.GetAntikKentlerList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "trafik.getKameraList":
		res, err := sdk.Trafik.GetKameraList(ctx)
		return len(res), err
	case "tramvay.getHatList":
		res, err := sdk.Tramvay.GetHatList(ctx)
		return len(res), err
	case "tren.getTrenGarlariList":
		res, err := sdk.Tren.GetTrenGarlariList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	case "turuncucember.getIsletmeler":
		res, err := sdk.TuruncuCember.GetIsletmeler(ctx)
		return len(res), err
	case "tuvalet.getModulerTuvaletler":
		res, err := sdk.Tuvalet.GetModulerTuvaletler(ctx, endpoints.CKANDatastoreSearchOptions{})
		if err != nil {
			return 0, err
		}
		return len(res.Records), nil
	case "vapur.getGunler":
		res, err := sdk.Vapur.GetCalismaGunleri(ctx)
		return len(res), err
	case "wizmirnet.getList":
		res, err := sdk.Wizmirnet.GetList(ctx)
		if err != nil {
			return 0, err
		}
		return len(res.Kayitlar), nil
	default:
		return 0, os.ErrInvalid
	}
}
