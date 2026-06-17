package tests

import (
	"context"
	"testing"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go"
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

	t.Run("Afetler - GetAcilDurumToplanmaAlanlari", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := izmirClient.Afetler.GetAcilDurumToplanmaAlanlari(ctx)
		if err != nil {
			t.Fatalf("Live request failed: %v", err)
		}
		t.Logf("Success! Found %d disaster assembly areas.", res.KayitSayisi)
	})
}
