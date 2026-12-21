package core

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func TestOnemliYerWrapper_LivePayload(t *testing.T) {
	// Trimmed copy of GET ibb/cbs/muhtarliklar recorded on 2026-12-21.
	data, err := os.ReadFile("testdata/cbs_muhtarliklar.json")
	if err != nil {
		t.Fatal(err)
	}

	var w OnemliYerWrapper[DefaultOnemliYer]
	if err := json.Unmarshal(data, &w); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if w.KayitSayisi != 1297 || w.SayfaNumarasi != 1 || w.SayfaBasinaKayitSayisi != 10 || w.ToplamSayfaSayisi != 130 {
		t.Errorf("counts = %d/%d/%d/%d, want 1297/1/10/130",
			w.KayitSayisi, w.SayfaNumarasi, w.SayfaBasinaKayitSayisi, w.ToplamSayfaSayisi)
	}
	if len(w.Kayitlar) != 3 {
		t.Fatalf("len(Kayitlar) = %d, want 3", len(w.Kayitlar))
	}

	r := w.Kayitlar[0]
	assertStr(t, "Adi", r.Adi, "Abdi İpekçi Mahallesi Muhtarlığı")
	assertStr(t, "IlceAdi", r.IlceAdi, "KARABAĞLAR")
	assertStr(t, "MahalleAdi", r.MahalleAdi, "ABDİ İPEKÇİ")
	assertStr(t, "KapiNo", r.KapiNo, "44")
	assertStr(t, "Yol", r.Yol, "3694")
	assertStr(t, "Aciklama", r.Aciklama, "Muhtar Adı: Serhat TUĞRA")
	if r.IlceID == nil || *r.IlceID != 19 {
		t.Errorf("IlceID = %v, want 19", r.IlceID)
	}
	if r.MahalleID != nil {
		t.Errorf("MahalleID = %v, want nil", *r.MahalleID)
	}
	if r.ID != nil {
		t.Errorf("ID = %v, want nil", *r.ID)
	}
	if r.Enlem == nil || math.Abs(*r.Enlem-38.36661488661) > 1e-9 {
		t.Errorf("Enlem = %v, want 38.36661488661", r.Enlem)
	}
	if r.Boylam == nil || math.Abs(*r.Boylam-27.119590705264) > 1e-9 {
		t.Errorf("Boylam = %v, want 27.119590705264", r.Boylam)
	}
}

func TestOnemliYerWrapper_LegacyKeys(t *testing.T) {
	payload := `{
		"kayit_sayisi": 1,
		"sayfa_basina_kayit_sayisi": 20,
		"kayitlar": [{"Id": 2, "Adi": "Kordon", "IlceId": 5, "IlceAdi": "Konak", "MahalleId": 7, "MahalleAdi": "Alsancak"}]
	}`

	var w OnemliYerWrapper[DefaultOnemliYer]
	if err := json.Unmarshal([]byte(payload), &w); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if w.KayitSayisi != 1 || w.SayfaBasinaKayitSayisi != 20 || len(w.Kayitlar) != 1 {
		t.Fatalf("got %+v", w)
	}
	r := w.Kayitlar[0]
	assertStr(t, "Adi", r.Adi, "Kordon")
	assertStr(t, "IlceAdi", r.IlceAdi, "Konak")
	assertStr(t, "MahalleAdi", r.MahalleAdi, "Alsancak")
	if r.ID == nil || *r.ID != 2 || r.IlceID == nil || *r.IlceID != 5 || r.MahalleID == nil || *r.MahalleID != 7 {
		t.Errorf("ids = %v/%v/%v, want 2/5/7", r.ID, r.IlceID, r.MahalleID)
	}
}

func TestDefaultOnemliYer_IDForms(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    *int
		wantErr bool
	}{
		{name: "number", value: `19`, want: intPtr(19)},
		{name: "numeric string", value: `"19"`, want: intPtr(19)},
		{name: "padded string", value: `" 19 "`, want: intPtr(19)},
		{name: "null", value: `null`},
		{name: "empty string", value: `""`},
		{name: "non-numeric string", value: `"abc"`, wantErr: true},
		{name: "fraction", value: `1.5`, wantErr: true},
		{name: "bool", value: `true`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d DefaultOnemliYer
			err := json.Unmarshal([]byte(`{"ILCEID": `+tt.value+`}`), &d)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "IlceId") {
					t.Fatalf("err = %v, want error naming IlceId", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if (d.IlceID == nil) != (tt.want == nil) || (d.IlceID != nil && *d.IlceID != *tt.want) {
				t.Errorf("IlceID = %v, want %v", d.IlceID, tt.want)
			}
		})
	}
}

func TestDefaultOnemliYer_MissingRecordsKey(t *testing.T) {
	var w OnemliYerWrapper[DefaultOnemliYer]
	if err := json.Unmarshal([]byte(`{"kayit_sayisi": 0}`), &w); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if w.Kayitlar != nil {
		t.Errorf("Kayitlar = %v, want nil", w.Kayitlar)
	}
}

func assertStr(t *testing.T, field string, got *string, want string) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("%s = %v, want %q", field, got, want)
	}
}

func intPtr(n int) *int { return &n }
