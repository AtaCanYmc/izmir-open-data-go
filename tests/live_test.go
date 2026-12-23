package tests

import (
	"context"
	"testing"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

// TestLiveEndpoints runs real network requests against the Izmir Open Data API.
// Run this with: go test -v ./tests
func TestLiveEndpoints(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping live tests in short mode")
	}

	izmirClient := izmir.New()

	t.Run("Bisim - GetIstasyonList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Bisim.GetIstasyonList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if res.KayitSayisi == 0 {
			t.Log("Warning: 0 records returned, but request was successful.")
		} else {
			t.Logf("Success! Found %d stations.", res.KayitSayisi)
		}
	})

	t.Run("Eczaneler - GetNobetciList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Eczaneler.GetNobetciList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Logf("Success! Found %d pharmacies on duty.", len(res))
	})

	t.Run("Saglik - GetHastanelerList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Saglik.GetHastanelerList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if len(res.Kayitlar) == 0 {
			t.Errorf("KayitSayisi = %d but no hospital records decoded", res.KayitSayisi)
		}
		t.Logf("Success! Found %d hospitals.", res.KayitSayisi)
	})

	t.Run("Otopark - GetList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Otopark.GetList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Logf("Success! Found %d parking lots.", len(res))
	})

	t.Run("Muhtarliklar - GetList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Muhtarliklar.GetList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if len(res.Kayitlar) == 0 {
			t.Errorf("KayitSayisi = %d but no neighborhood headman records decoded", res.KayitSayisi)
		}
		t.Logf("Success! Found %d neighborhood headmen.", res.KayitSayisi)
	})

	t.Run("Etkinlikler - GetList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Etkinlikler.GetList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Logf("Success! Found %d events.", len(res))
	})

	t.Run("Etkinlikler - GetEtkinlikById", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		events, err := izmirClient.Etkinlikler.GetList(ctx)
		if err != nil {
			t.Fatalf("Live event list failed: %v", err)
		}
		if len(events) == 0 {
			t.Skip("No current events to inspect")
		}
		event := events[0]
		detail, err := izmirClient.Etkinlikler.GetEtkinlikById(ctx, event.Id)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if detail == nil || detail.Adi == nil || *detail.Adi == "" {
			t.Fatalf("no event detail returned for ID %d", event.Id)
		}
		if event.EtkinlikMerkezi != "" && (detail.EtkinlikMerkezi == nil || detail.EtkinlikMerkezi.Adi == "") {
			t.Errorf("no venue details returned for event ID %d", event.Id)
		}
		t.Logf("Success! Fetched event %d with %d sessions.", event.Id, len(detail.SeansListesi))
	})

	t.Run("Afetler - GetAcilDurumToplanmaAlanlari", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Afetler.GetAcilDurumToplanmaAlanlari(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Logf("Success! Found %d disaster assembly areas.", res.KayitSayisi)
	})

	t.Run("Cografi - GetAdaYarimadaList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Cografi.GetAdaYarimadaList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched islands/peninsulas.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Egitim - GetUniversitelerList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Egitim.GetUniversitelerList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched universities.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Hizmet - GetHizmetNoktaList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Hizmet.GetHizmetNoktaList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched service points.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Iklim - GetHavaKalitesiIstasyonlari", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Iklim.GetHavaKalitesiIstasyonlari(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched air quality stations.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Izban - GetIstasyonList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Izban.GetIstasyonList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched IZBAN stations.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("IzmirimKart - GetDolumNoktalari", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.IzmirimKart.GetDolumNoktalari(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched IzmirimKart fill points.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Izsu - GetBarajSuDurumu", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := izmirClient.Izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if len(res.Data) == 0 {
			t.Errorf("no dam statuses returned")
		}
		t.Logf("Success! Fetched %d dam statuses.", len(res.Data))
	})

	t.Run("Izsu - GetBarajTesisleri", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := izmirClient.Izsu.GetBarajTesisleri(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if len(res.Data) == 0 {
			t.Errorf("no facilities returned")
		}
		t.Logf("Success! Fetched %d facilities.", len(res.Data))
	})

	t.Run("Iztek - GetAskidaIzmirimKartIstatistik", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Iztek.GetAskidaIzmirimKartIstatistik(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched Askida IzmirimKart stats.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Kamu - GetBelediyelerList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Kamu.GetBelediyelerList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched municipalities.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Kutuphane - GetKutuphanelerList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Kutuphane.GetKutuphanelerList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched libraries.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Metro - GetIstasyonList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Metro.GetIstasyonList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched Metro stations.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Pazarlar - GetList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Pazarlar.GetList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched markets.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Plaj - GetPlajlarList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Plaj.GetPlajlarList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched beaches.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Sosyal - GetHuzurevleriList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Sosyal.GetHuzurevleriList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched nursing homes.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Spor - GetStadyumlarList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Spor.GetStadyumlarList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched stadiums.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Taksi - GetDurakList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Taksi.GetDurakList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched taxi stops.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Tarihi - GetTarihiCarsiHanlarList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Tarihi.GetTarihiCarsiHanlarList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched historical bazaars.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Trafik - GetKameraList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Trafik.GetKameraList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched traffic cameras.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Tramvay - GetHatList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Tramvay.GetHatList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched tram lines.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Tren - GetTrenGarlariList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Tren.GetTrenGarlariList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched train stations.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Vapur - GetIskeleList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Vapur.GetIskeleList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched ferry ports.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})

	t.Run("Vapur - GetHareketSaatleriByHat", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		plan, err := izmirClient.Vapur.GetHareketSaatleriByHat(ctx, "1", 1)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		if plan == nil || plan.GunID != 1 || plan.IskeleID != 1 || len(plan.Seferler) == 0 {
			t.Fatalf("unexpected pier timetable: %+v", plan)
		}
		if plan.Seferler[0].KalkisSaati == "" || len(plan.Seferler[0].VarisYerleri) == 0 {
			t.Errorf("incomplete departure: %+v", plan.Seferler[0])
		}
		t.Logf("Success! Fetched %d ferry departures.", len(plan.Seferler))
	})

	t.Run("Wizmirnet - GetList", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Wizmirnet.GetList(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Log("Success! Fetched Wizmirnet points.")
		_ = res // to avoid unused variable error if struct doesn't have KayitSayisi
	})
}
