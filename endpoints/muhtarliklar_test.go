package endpoints

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// TestMuhtarliklarEndpoint_GetList_LivePayload decodes the live CBS shape
// through an embedding type, which relies on the promoted
// core.DefaultOnemliYer.UnmarshalJSON.
func TestMuhtarliklarEndpoint_GetList_LivePayload(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ibb/cbs/muhtarliklar" {
			t.Errorf("path = %q, want /ibb/cbs/muhtarliklar", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"sayfadaki_kayitsayisi": 10,
			"kayit_sayisi": 1297,
			"sayfa_numarasi": 1,
			"toplam_sayfa_sayisi": 130,
			"onemliyer": [
				{"ILCE": "KARABAĞLAR", "KAPINO": "44", "ENLEM": 38.36, "ILCEID": "19", "MAHALLE": "ABDİ İPEKÇİ", "MAHALLEID": null, "ADI": "Abdi İpekçi Mahallesi Muhtarlığı", "BOYLAM": 27.11, "YOL": "3694"},
				{"ILCE": "SELÇUK", "KAPINO": "13C", "ENLEM": 37.94, "ILCEID": "10", "MAHALLE": "ATATÜRK", "MAHALLEID": null, "ADI": "Acarlar Mahallesi Muhtarlığı", "BOYLAM": 27.37, "YOL": "1014"}
			]
		}`))
	}))
	defer mockServer.Close()

	c := client.NewClient(client.WithHTTPClient(mockServer.Client()))
	c.BaseURL = mockServer.URL + "/"

	res, err := NewMuhtarliklarEndpoint(c).GetList(context.Background())
	if err != nil {
		t.Fatalf("GetList: %v", err)
	}
	if res.KayitSayisi != 1297 || res.SayfaBasinaKayitSayisi != 10 {
		t.Errorf("counts = %d/%d, want 1297/10", res.KayitSayisi, res.SayfaBasinaKayitSayisi)
	}
	if len(res.Kayitlar) != 2 {
		t.Fatalf("len(Kayitlar) = %d, want 2", len(res.Kayitlar))
	}
	m := res.Kayitlar[1]
	if m.Adi == nil || *m.Adi != "Acarlar Mahallesi Muhtarlığı" {
		t.Errorf("Adi = %v", m.Adi)
	}
	if m.IlceAdi == nil || *m.IlceAdi != "SELÇUK" {
		t.Errorf("IlceAdi = %v", m.IlceAdi)
	}
	if m.IlceID == nil || *m.IlceID != 10 {
		t.Errorf("IlceID = %v, want 10", m.IlceID)
	}
}
