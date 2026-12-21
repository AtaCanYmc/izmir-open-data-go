package endpoints

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestEtkinlikler_GetEtkinlikById(t *testing.T) {
	// Event 6835 from the live API on 2026-12-21; long HTML fields shortened.
	body, err := os.ReadFile("testdata/etkinlikler_detail.json")
	if err != nil {
		t.Fatal(err)
	}
	c := newJSONTestClient(t, "/ibb/kultursanat/etkinlikler/6835", string(body))
	detail, err := NewEtkinliklerEndpoint(c).GetEtkinlikById(context.Background(), 6835)
	if err != nil {
		t.Fatal(err)
	}
	if detail == nil || detail.Adi == nil || !strings.Contains(*detail.Adi, "İzmir Mutfak Müzesi") {
		t.Fatalf("detail = %+v", detail)
	}
	if detail.Tur == nil || *detail.Tur != "SERGİ" || detail.Aciklama == nil || !strings.HasPrefix(*detail.Aciklama, "<p ") ||
		detail.AciklamaOzeti == nil || !strings.HasPrefix(*detail.AciklamaOzeti, "<p ") {
		t.Errorf("event description = %+v", detail)
	}
	if detail.KucukAfis == nil || !strings.HasSuffix(*detail.KucukAfis, "20260410_114307_ic.jpg") ||
		detail.Resim == nil || !strings.HasSuffix(*detail.Resim, "20260410_114302_etkinlik.jpg") ||
		detail.EtkinlikUrl == nil || *detail.EtkinlikUrl == "" {
		t.Errorf("event media = %+v", detail)
	}
	venue := detail.EtkinlikMerkezi
	if venue == nil || venue.ID != 25 || venue.Adi != "İlçe Çok Amaçlı Salonlar" || venue.Adres != "&#199;ırpı, &#214;ren, Kemalpaşa vb." {
		t.Fatalf("venue = %+v", venue)
	}
	if venue.KoordinatX != "" || venue.KoordinatY != "" || venue.Hakkinda != "" || venue.Telefon != " " ||
		venue.Iletisim != "&nbsp;" || venue.Ulasim != "&nbsp;" || !strings.HasPrefix(venue.Aciklama, "<p>") ||
		!strings.HasSuffix(venue.Resim, "etkinlikmerkezi25.jpg") {
		t.Errorf("venue details = %+v", venue)
	}
	if len(detail.SeansListesi) != 1 {
		t.Fatalf("sessions = %+v", detail.SeansListesi)
	}
	session := detail.SeansListesi[0]
	if !session.UcretsizMi || session.BiletSatisLinki != nil || session.DolulukOrani != 0 ||
		session.SeansBaslangicTarihi != "2026-04-02T08:00:00" || session.SeansBitisTarihi != "2026-12-31T17:00:00" ||
		session.SatisaSunusTarihi != "2026-04-02T08:00:00" || session.BiletSatisAciklama == "" {
		t.Errorf("session = %+v", session)
	}
}

func TestEtkinlikler_GetEtkinlikById_EmptyDetail(t *testing.T) {
	// Event 6834 returned HTTP 200 with all fields null on 2026-12-21.
	body, err := os.ReadFile("testdata/etkinlikler_detail_empty.json")
	if err != nil {
		t.Fatal(err)
	}
	c := newJSONTestClient(t, "/ibb/kultursanat/etkinlikler/6834", string(body))
	detail, err := NewEtkinliklerEndpoint(c).GetEtkinlikById(context.Background(), 6834)
	if err != nil {
		t.Fatal(err)
	}
	if detail == nil || detail.Adi != nil || detail.Tur != nil || detail.Aciklama != nil || detail.AciklamaOzeti != nil ||
		detail.KucukAfis != nil || detail.Resim != nil || detail.EtkinlikUrl != nil ||
		detail.EtkinlikMerkezi != nil || detail.SeansListesi != nil {
		t.Errorf("empty detail = %+v", detail)
	}
}

func TestEtkinlikler_GetEtkinlikById_TicketInformation(t *testing.T) {
	body := `{"SeansListesi":[{"DolulukOranı":42.5,"BiletSatisLinki":"https://example.com/tickets","UcretsizMi":false,"BiletSatisAciklama":"Bilet satışı"}]}`
	c := newJSONTestClient(t, "/ibb/kultursanat/etkinlikler/1", body)
	detail, err := NewEtkinliklerEndpoint(c).GetEtkinlikById(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if detail == nil || len(detail.SeansListesi) != 1 {
		t.Fatalf("detail = %+v", detail)
	}
	session := detail.SeansListesi[0]
	if session.DolulukOrani != 42.5 || session.UcretsizMi || session.BiletSatisLinki == nil ||
		*session.BiletSatisLinki != "https://example.com/tickets" || session.BiletSatisAciklama != "Bilet satışı" {
		t.Errorf("session = %+v", session)
	}
}

func TestEtkinlikler_GetList(t *testing.T) {
	body, err := os.ReadFile("testdata/etkinlikler_list.json")
	if err != nil {
		t.Fatal(err)
	}
	c := newJSONTestClient(t, "/ibb/kultursanat/etkinlikler", string(body))
	events, err := NewEtkinliklerEndpoint(c).GetList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("event count = %d, want 1", len(events))
	}
	event := events[0]
	if event.Id != 6835 || event.EtkinlikMerkezi != "İlçe Çok Amaçlı Salonlar" || !event.UcretsizMi || event.BiletSatisLinki != nil {
		t.Errorf("event = %+v", event)
	}
	if event.EtkinlikBaslamaTarihi != "2026-04-02T08:00:00" || event.EtkinlikBitisTarihi != "2026-12-31T17:00:00" {
		t.Errorf("event dates = %+v", event)
	}
}
