package endpoints

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

const testFacility = "c7623aa5-5e0d-4fa5-5f6e-08de4e88add2"

func newIzsuTest(t *testing.T, check func(path string, q url.Values), body string) *IzsuEndpoint {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		check(r.URL.Path, r.URL.Query())
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := client.NewClient(client.WithHTTPClient(srv.Client()))
	c.BaseURL = srv.URL + "/api/"
	c.OpenDataBaseURL = srv.URL + "/od/"
	return NewIzsuEndpoint(c)
}

func TestIzsu_GetBarajSuDurumu(t *testing.T) {
	body := `{"date":"2026-12-18","data":[{"id":"x","date":"2026-12-18","waterStatus":131423000.00,"occupancyRate":38.96,"waterLevel":51.41,"damWellFacility":{"id":"` + testFacility + `","name":"Tahtalı Barajı"}}],"statusCode":200,"ok":true,"errorMessage":null}`
	tests := []struct {
		name  string
		opts  IzsuBarajSuDurumuOptions
		query string
	}{
		{"latest", IzsuBarajSuDurumuOptions{}, ""},
		{"day", IzsuBarajSuDurumuOptions{Tarih: time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)}, "date=2026-12-01"},
		{"year", IzsuBarajSuDurumuOptions{Yil: 2025}, "year=2025"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newIzsuTest(t, func(path string, q url.Values) {
				if path != "/od/AcikVeriIzsuApi/DamWaterStatus" || q.Encode() != tt.query {
					t.Errorf("got %s?%s, want query %q", path, q.Encode(), tt.query)
				}
			}, body)
			res, err := e.GetBarajSuDurumu(context.Background(), tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			if *res.Date != "2026-12-18" || !res.OK || res.Data[0].OccupancyRate != 38.96 || *res.Data[0].DamWellFacility.Name != "Tahtalı Barajı" {
				t.Errorf("got %+v", res)
			}
		})
	}

	e := NewIzsuEndpoint(client.NewClient())
	for _, bad := range []IzsuBarajSuDurumuOptions{{Tarih: time.Now(), Yil: 2025}, {Yil: 25}} {
		if _, err := e.GetBarajSuDurumu(context.Background(), bad); err == nil {
			t.Errorf("%+v: want error", bad)
		}
	}
}

func TestIzsu_SuKaliteRaporu(t *testing.T) {
	e := newIzsuTest(t, func(path string, q url.Values) {
		if path != "/od/AcikVeriIzsuApi/WaterQualityAnalysisReport/WithTypeList" {
			t.Errorf("path = %q", path)
		}
		if q.Get("damFellFacilityId") != testFacility || q.Get("analysisDate") != "2026-03-02" {
			t.Errorf("query = %q", q.Encode())
		}
	}, `{"analysisDate":"2026-03-02","data":{"analysisDate":"2026-03-02","types":[{"waterQualityAnalysisType":{"id":"t","name":"Fiziksel"},"parameters":[{"rawWater":"0,578","unit":"µg/lt "}]}]},"statusCode":200,"ok":true,"errorMessage":null}`)

	res, err := e.GetSuKaliteRaporuGruplu(context.Background(), testFacility, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if *res.AnalysisDate != "2026-03-02" || *res.Data.Types[0].Parameters[0].RawWater != "0,578" {
		t.Errorf("got %+v", res.Data)
	}

	plain := NewIzsuEndpoint(client.NewClient())
	if _, err := plain.GetSuKaliteRaporu(context.Background(), "../etc", time.Time{}); err == nil {
		t.Error("non-UUID facility: want error")
	}
}

func TestIzsu_GetAskidaFaturaListesi(t *testing.T) {
	e := newIzsuTest(t, func(path string, q url.Values) {
		want := url.Values{"$top": {"3"}, "$skip": {"6"}, "$count": {"true"}, "$filter": {"ilce eq 'KONAK'"}}
		if path != "/od/AcikVeriIzsu/askida-fatura-listesi" || q.Encode() != want.Encode() {
			t.Errorf("got %s?%s", path, q.Encode())
		}
	}, `{"@odata.count":2173,"value":[{"faturaAdet":37,"ilce":"KONAK","mahalle":"MİTHATPAŞA","tutar":36952.64,"kapanmaTarihi":"2023-01-04T21:00:00+00:00"}]}`)

	res, err := e.GetAskidaFaturaListesi(context.Background(), IzsuODataOptions{Limit: 3, Offset: 6, Filter: "ilce eq 'KONAK'"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 2173 || *res.Value[0].FaturaAdet != 37 || *res.Value[0].Tutar != 36952.64 {
		t.Errorf("got %+v", res)
	}

	plain := NewIzsuEndpoint(client.NewClient())
	for _, bad := range []IzsuODataOptions{{Limit: 10001}, {Limit: -1}, {Offset: -1}} {
		if _, err := plain.GetAskidaFaturaListesi(context.Background(), bad); err == nil {
			t.Errorf("%+v: want error", bad)
		}
	}
}

func TestIzsu_OldAPIRoutes(t *testing.T) {
	tests := []struct {
		wantPath string
		call     func(e *IzsuEndpoint) error
	}{
		{"/api/izsu/suuretiminindagilimi/2025", func(e *IzsuEndpoint) error {
			_, err := e.GetSuUretimiDagilimiByYil(context.Background(), 2025)
			return err
		}},
		{"/api/izsu/cevreilcesuanalizleri", func(e *IzsuEndpoint) error { _, err := e.GetCevreIlceSuAnalizi(context.Background()); return err }},
		{"/api/izsu/subeler", func(e *IzsuEndpoint) error { _, err := e.GetSubeList(context.Background()); return err }},
		{"/api/izsu/vezneler", func(e *IzsuEndpoint) error { _, err := e.GetVezneList(context.Background()); return err }},
		{"/od/AcikVeriIzsuApi/DamWellFacility", func(e *IzsuEndpoint) error { _, err := e.GetBarajTesisleri(context.Background()); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.wantPath, func(t *testing.T) {
			e := newIzsuTest(t, func(path string, q url.Values) {
				if path != tt.wantPath {
					t.Errorf("path = %q, want %q", path, tt.wantPath)
				}
			}, `null`)
			if err := tt.call(e); err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, err := NewIzsuEndpoint(client.NewClient()).GetSuUretimiDagilimiByYil(context.Background(), 99); err == nil {
		t.Error("two-digit year: want error")
	}
}
