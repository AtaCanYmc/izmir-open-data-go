package endpoints

import (
	"context"
	"os"
	"testing"
)

func TestVapur_GetHareketSaatleriByHat(t *testing.T) {
	// First three departures from the live Konak timetable on 2026-12-21.
	body, err := os.ReadFile("testdata/vapur_iskele_seferleri.json")
	if err != nil {
		t.Fatal(err)
	}
	c := newJSONTestClient(t, "/izdeniz/iskelesefersaatleri/1/1", string(body))
	plan, err := NewVapurEndpoint(c).GetHareketSaatleriByHat(context.Background(), "1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if plan == nil || plan.GunID != 1 || plan.IskeleID != 1 || len(plan.Seferler) != 3 {
		t.Fatalf("plan = %+v", plan)
	}
	wantTimes := []string{"07:30:00", "07:40:00", "07:50:00"}
	wantPiers := []string{"Karşıyaka", "Bostanlı", "Karşıyaka"}
	for i, sefer := range plan.Seferler {
		if sefer.ArabaliVapurSeferi || sefer.KalkisSaati != wantTimes[i] || sefer.Aciklama != "" {
			t.Errorf("departure %d = %+v", i, sefer)
		}
		if len(sefer.VarisYerleri) != 1 || sefer.VarisYerleri[0].IskeleAdi != wantPiers[i] {
			t.Errorf("departure %d destinations = %+v", i, sefer.VarisYerleri)
		}
		if sefer.IptalMi != nil || sefer.IptalAciklama != nil {
			t.Errorf("departure %d cancellation fields must be nil", i)
		}
	}
}

func TestVapur_GetHareketSaatleriByHat_Cancellation(t *testing.T) {
	body := `{"gunId":2,"iskeleId":7,"seferler":[
		{"arabaliVapurSeferi":true,"KalkisSaati":"09:00:00","VarisYerleri":[{"iskeleAdi":"Bostanlı"},{"iskeleAdi":"Üçkuyular"}],"Aciklama":"Ek sefer","IptalMi":true,"IptalAciklama":"Hava koşulları"},
		{"arabaliVapurSeferi":false,"KalkisSaati":"10:00:00","VarisYerleri":[],"Aciklama":"","IptalMi":false,"IptalAciklama":""}
	]}`
	c := newJSONTestClient(t, "/izdeniz/iskelesefersaatleri/7/2", body)
	plan, err := NewVapurEndpoint(c).GetHareketSaatleriByHat(context.Background(), "7", 2)
	if err != nil {
		t.Fatal(err)
	}
	if plan == nil || plan.GunID != 2 || plan.IskeleID != 7 || len(plan.Seferler) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	cancelled := plan.Seferler[0]
	if !cancelled.ArabaliVapurSeferi || cancelled.KalkisSaati != "09:00:00" || cancelled.Aciklama != "Ek sefer" {
		t.Errorf("cancelled departure = %+v", cancelled)
	}
	if len(cancelled.VarisYerleri) != 2 || cancelled.VarisYerleri[0].IskeleAdi != "Bostanlı" || cancelled.VarisYerleri[1].IskeleAdi != "Üçkuyular" {
		t.Errorf("destinations = %+v", cancelled.VarisYerleri)
	}
	if cancelled.IptalMi == nil || !*cancelled.IptalMi || cancelled.IptalAciklama == nil || *cancelled.IptalAciklama != "Hava koşulları" {
		t.Errorf("cancelled departure cancellation fields = %+v", cancelled)
	}
	scheduled := plan.Seferler[1]
	if scheduled.IptalMi == nil || *scheduled.IptalMi || scheduled.IptalAciklama == nil || *scheduled.IptalAciklama != "" {
		t.Errorf("scheduled departure cancellation fields = %+v", scheduled)
	}
}
