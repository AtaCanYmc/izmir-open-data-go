package core

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// DefaultOnemliYer represents common fields for points of interest.
//
// It decodes both the PascalCase keys (Adi, IlceAdi, IlceId) and the upper-case
// keys the live CBS service sends (ADI, ILCE, ILCEID, MAHALLE, YOL). ID fields
// accept a JSON number, a numeric string, null or an empty string.
//
// Types that embed DefaultOnemliYer inherit its UnmarshalJSON method, which
// decodes only the fields declared here. An embedding type that adds its own
// fields must define its own UnmarshalJSON.
type DefaultOnemliYer struct {
	ID            *int     `json:"Id"`
	Adi           *string  `json:"Adi"`
	Aciklama      *string  `json:"Aciklama"`
	Boylam        *float64 `json:"Boylam"`
	Enlem         *float64 `json:"Enlem"`
	IlceID        *int     `json:"IlceId"`
	IlceAdi       *string  `json:"IlceAdi"`
	MahalleID     *int     `json:"MahalleId"`
	MahalleAdi    *string  `json:"MahalleAdi"`
	KapiNo        *string  `json:"KapiNo"`
	Yol           *string  `json:"Yol"`
	Telefon       *string  `json:"Telefon"`
	Eposta        *string  `json:"Eposta"`
	WebAdresi     *string  `json:"WebAdresi"`
	ResimURL      *string  `json:"ResimUrl"`
	YolTarifiKisa *string  `json:"YolTarifiKisa"`
}

// UnmarshalJSON decodes a CBS record in either key style.
func (d *DefaultOnemliYer) UnmarshalJSON(b []byte) error {
	type plain DefaultOnemliYer
	aux := struct {
		*plain
		// Shallower fields take precedence over the embedded ones with the same key.
		ID        json.RawMessage `json:"Id"`
		IlceID    json.RawMessage `json:"IlceId"`
		MahalleID json.RawMessage `json:"MahalleId"`
		Ilce      *string         `json:"ILCE"`
		Mahalle   *string         `json:"MAHALLE"`
	}{plain: (*plain)(d)}

	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	var err error
	if d.ID, err = parseFlexInt(aux.ID, "Id"); err != nil {
		return err
	}
	if d.IlceID, err = parseFlexInt(aux.IlceID, "IlceId"); err != nil {
		return err
	}
	if d.MahalleID, err = parseFlexInt(aux.MahalleID, "MahalleId"); err != nil {
		return err
	}
	if d.IlceAdi == nil {
		d.IlceAdi = aux.Ilce
	}
	if d.MahalleAdi == nil {
		d.MahalleAdi = aux.Mahalle
	}
	return nil
}

// parseFlexInt reads an integer sent as a JSON number or a numeric string.
// Missing, null and empty-string values yield nil.
func parseFlexInt(raw json.RawMessage, field string) (*int, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return nil, nil
	}
	if strings.HasPrefix(s, `"`) {
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("core: %s: %w", field, err)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil, fmt.Errorf("core: %s: invalid integer %q", field, s)
	}
	return &n, nil
}

// OnemliYerWrapper represents a response wrapper for important places.
//
// The live CBS service sends records under "onemliyer" and the page size under
// "sayfadaki_kayitsayisi"; the "kayitlar" and "sayfa_basina_kayit_sayisi" keys
// are accepted too.
//
// Kayitlar holds every record. The service reports page fields such as a page
// size of 10, but on 2026-12-21 it returned all records in one response and
// ignored page query parameters, so callers need no paging.
type OnemliYerWrapper[T any] struct {
	KayitSayisi            int `json:"kayit_sayisi"`
	SayfaNumarasi          int `json:"sayfa_numarasi"`
	SayfaBasinaKayitSayisi int `json:"sayfa_basina_kayit_sayisi"`
	ToplamSayfaSayisi      int `json:"toplam_sayfa_sayisi"`
	Kayitlar               []T `json:"kayitlar"`
}

// UnmarshalJSON decodes the wrapper in either key style.
func (w *OnemliYerWrapper[T]) UnmarshalJSON(b []byte) error {
	var aux struct {
		KayitSayisi            int  `json:"kayit_sayisi"`
		SayfaNumarasi          int  `json:"sayfa_numarasi"`
		SayfaBasinaKayitSayisi *int `json:"sayfa_basina_kayit_sayisi"`
		SayfadakiKayitSayisi   *int `json:"sayfadaki_kayitsayisi"`
		ToplamSayfaSayisi      int  `json:"toplam_sayfa_sayisi"`
		Kayitlar               []T  `json:"kayitlar"`
		Onemliyer              []T  `json:"onemliyer"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	w.KayitSayisi = aux.KayitSayisi
	w.SayfaNumarasi = aux.SayfaNumarasi
	w.ToplamSayfaSayisi = aux.ToplamSayfaSayisi
	switch {
	case aux.SayfaBasinaKayitSayisi != nil:
		w.SayfaBasinaKayitSayisi = *aux.SayfaBasinaKayitSayisi
	case aux.SayfadakiKayitSayisi != nil:
		w.SayfaBasinaKayitSayisi = *aux.SayfadakiKayitSayisi
	}
	w.Kayitlar = aux.Kayitlar
	if aux.Onemliyer != nil {
		w.Kayitlar = aux.Onemliyer
	}
	return nil
}
