package core

// DefaultOnemliYer represents common fields for points of interest.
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
	Telefon       *string  `json:"Telefon"`
	Eposta        *string  `json:"Eposta"`
	WebAdresi     *string  `json:"WebAdresi"`
	ResimURL      *string  `json:"ResimUrl"`
	YolTarifiKisa *string  `json:"YolTarifiKisa"`
}

// OnemliYerWrapper represents a paginated response wrapper for important places.
type OnemliYerWrapper[T any] struct {
	KayitSayisi            int `json:"kayit_sayisi"`
	SayfaNumarasi          int `json:"sayfa_numarasi"`
	SayfaBasinaKayitSayisi int `json:"sayfa_basina_kayit_sayisi"` // Also handles "sayfadaki_kayitsayisi" in UnmarshalJSON if needed
	ToplamSayfaSayisi      int `json:"toplam_sayfa_sayisi"`
	Kayitlar               []T `json:"kayitlar"` // Also handles "onemliyer"
}
