package endpoints

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

func TestPlaj_GetMaviBayrakliPlajlarList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ibb/cbs/mavibayrakplajlar" {
			t.Errorf("path = %q, want /ibb/cbs/mavibayrakplajlar", r.URL.Path)
		}
		w.Write([]byte(`{"sayfadaki_kayitsayisi":1,"kayit_sayisi":65,"sayfa_numarasi":1,"onemliyer":[{"ILCE":"ALİAĞA","ADI":"Ağapark Plajı","ENLEM":38.83,"BOYLAM":26.96}]}`))
	}))
	defer srv.Close()

	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/"

	got, err := NewPlajEndpoint(c).GetMaviBayrakliPlajlarList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.KayitSayisi != 65 || len(got.Kayitlar) != 1 || got.Kayitlar[0].Adi == nil || *got.Kayitlar[0].Adi != "Ağapark Plajı" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestEshot_GetHatHareketSaatleri(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/AcikVeriEshot/Seferler/HareketSaatleriniGetir" {
			t.Errorf("path = %q", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("hatNo") != "5" || q.Get("yon") != "1" || q.Get("tarih") != "14.11.2026" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		w.Write([]byte(`{"Kod":0,"DataId":null,"Mesaj":"","Data":[{"Tarih":"2026-11-14T00:00:00","HatNo":"5","SaatNo":1.0,"Saat":"06:00","Tarife":null,"Engelli":"E","Cift_Engelli":"","Elektrikli":"","Bisikletli":"B","Yon":"GİDİŞ","AracTipiKodu":1.0,"AracTipiAdi":"SOLO","ServisSuresi":40,"IsyeriId":1.0,"IsyeriAdi":"E","Sezon":2,"SezonAdi":"KIŞ","Program":1,"ProgramAdi":"Haftaiçi"}],"DataKayitSayisi":1}`))
	}))
	defer srv.Close()

	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.OpenDataBaseURL = srv.URL + "/"
	ep := NewEshotEndpoint(c)

	if _, err := ep.GetHatHareketSaatleri(context.Background(), 0, 1, time.Time{}); err == nil {
		t.Error("expected error for hatNo=0")
	}
	if _, err := ep.GetHatHareketSaatleri(context.Background(), 5, 3, time.Time{}); err == nil {
		t.Error("expected error for yon=3")
	}

	d := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	got, err := ep.GetHatHareketSaatleri(context.Background(), 5, 1, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Saat != "06:00" || got[0].Bisikletli != "B" || got[0].ServisSuresi != 40 {
		t.Fatalf("unexpected rows: %+v", got)
	}
}

func TestEshot_GetBaglantiTipleri_JSONAndCSV(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		body        string
	}{
		{
			name:        "json envelope",
			contentType: "application/json; charset=utf-8",
			body:        `{"Kod":0,"Data":[{"Id":1.0,"Adi":"METRO"},{"Id":2.0,"Adi":"IZBAN"}]}`,
		},
		{
			name:        "json array",
			contentType: "application/json",
			body:        `[{"Id":1,"Adi":"METRO"},{"Id":2,"Adi":"IZBAN"}]`,
		},
		{
			name:        "csv semicolon with BOM",
			contentType: "text/csv; charset=utf-8",
			body:        "\uFEFFBAGLANTI_TIP_ID;ADI\n1;METRO\n2;IZBAN\n",
		},
		{
			name:        "csv comma",
			contentType: "text/plain",
			body:        "ID,ADI\n1,METRO\n2,IZBAN\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/AcikVeriEshot/Hatlar/BaglantiTipleriniGetir" {
					t.Errorf("path = %q", r.URL.Path)
				}
				w.Header().Set("Content-Type", tc.contentType)
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c := client.NewClient(client.WithHTTPClient(srv.Client()))
			c.OpenDataBaseURL = srv.URL + "/"

			got, err := NewEshotEndpoint(c).GetBaglantiTipleri(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 2 || got[0].ID != 1 || got[0].Adi != "METRO" || got[1].ID != 2 || got[1].Adi != "IZBAN" {
				t.Fatalf("got = %+v", got)
			}
		})
	}
}

func TestIzsu_GetTarifeListesi(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/AcikVeriIzsu/tarife-listesi" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Write([]byte(`[{"barajMetrekup":"0-20 m3","suFiyat":30.5,"aboneTipi":"KONUT","atiksuFiyat":15.25,"tur":"SU","gecTarih":"2026-12-31T21:00:00+00:00"}]`))
	}))
	defer srv.Close()

	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.OpenDataBaseURL = srv.URL + "/"

	got, err := NewIzsuEndpoint(c).GetTarifeListesi(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SuFiyat != 30.5 || got[0].AtiksuFiyat != 15.25 {
		t.Fatalf("got = %+v", got)
	}
}

func TestIzsu_GetAboneSayilari(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/AcikVeriIzsu/yillik-abone-sayilari/2025/01" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Write([]byte(`[{"yil":2025,"aboneTipiAdi":"KONUT","ilceAdi":"ÇEŞME","aboneSayisi":44}]`))
	}))
	defer srv.Close()

	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.OpenDataBaseURL = srv.URL + "/"
	ep := NewIzsuEndpoint(c)

	if _, err := ep.GetAboneSayilari(context.Background(), 99, 1); err == nil {
		t.Error("expected error for invalid year")
	}
	if _, err := ep.GetAboneSayilari(context.Background(), 2025, 13); err == nil {
		t.Error("expected error for invalid month")
	}

	got, err := ep.GetAboneSayilari(context.Background(), 2025, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].IlceAdi != "ÇEŞME" || got[0].AboneSayisi != 44 {
		t.Fatalf("got = %+v", got)
	}
}

type staticHTTPClient struct {
	body string
}

func (s staticHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/csv"}},
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Request:    req,
	}, nil
}

func TestIzsu_GetSuKayiplari(t *testing.T) {
	csvBody := "\uFEFFYIL;ILCE;TEMIN_SERVIS_BAGLANTISI_KAYIP;FIZIKI_KAYIPLAR;IZINLI_TUKETIM;FATURALANMAYAN_IZINLI_TUKETIM;GELIR_GETIRMEYEN_SU_MIKTARI;FATURALANAN_OLCULMEYEN_KULLANIM;FATURALANMAYAN_OLCULMEYEN_KULLANIM;SAYACLARDAKI_OLCUM_HATASI;SISTEME_GIREN_SU_MIKTARI;FATURALANAN_OLCULEN_KULLANIM;IDARI_KAYIPLAR;IZINSIZ_TUKETIM;FATURALANAN_IZINLI_SU_TUKETIMI;FATURALANMAYAN_OLCULEN_KULLANIM;GELIR_GETIREN_SU_MIKTARI;DEPOLARDA_MEYDANA_GELEN_KACAK;SU_KAYIPLARI\n" +
		"2019;ALİAĞA;1167899;1167899;3285437;49304;1225547;27622;35000;0;4461680;3208511;8344;8344;3236133;14304;3236133;0;1176243\n"

	c := client.NewClient(client.WithHTTPClient(staticHTTPClient{body: csvBody}))
	got, err := NewIzsuEndpoint(c).GetSuKayiplari(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Yil != 2019 || got[0].Ilce != "ALİAĞA" || got[0].SuKayiplari != 1176243 {
		t.Fatalf("got = %+v", got)
	}
}
