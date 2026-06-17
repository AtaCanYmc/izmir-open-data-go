package main

import (
	"context"
	"fmt"
	"log"

	"github.com/AtaCanYmc/izmir-open-data-go"
)

func main() {
	// 1. API İstemcisini oluştur
	izmirClient := izmir.New()
	ctx := context.Background()

	// 2. Hastaneleri Getir
	fmt.Println("--- Hastaneler ---")
	hastaneler, err := izmirClient.Saglik.GetHastanelerList(ctx)
	if err != nil {
		log.Printf("Hastaneler alınırken hata: %v\n", err)
	} else {
		fmt.Printf("Toplam %d hastane bulundu.\n", hastaneler.KayitSayisi)
		if len(hastaneler.Kayitlar) > 0 {
			ilkHastane := "Bilinmiyor"
			if hastaneler.Kayitlar[0].Adi != nil {
				ilkHastane = *hastaneler.Kayitlar[0].Adi
			}
			fmt.Printf("İlk Hastane: %s\n", ilkHastane)
		}
	}
	fmt.Println()

	// 3. Nöbetçi Eczaneleri Getir
	fmt.Println("--- Nöbetçi Eczaneler ---")
	eczaneList, err := izmirClient.Eczaneler.GetNobetciList(ctx)
	if err != nil {
		log.Printf("Nöbetçi eczaneler alınırken hata: %v\n", err)
	} else {
		fmt.Printf("Toplam %d nöbetçi eczane bulundu.\n", len(eczaneList))
		if len(eczaneList) > 0 {
			fmt.Printf("Örnek Nöbetçi Eczane: %s - %s\n", eczaneList[0].Adi, eczaneList[0].Bolge)
		}
	}
	fmt.Println()

	// 4. Muhtarlıkları Getir
	fmt.Println("--- Muhtarlıklar ---")
	muhtarliklar, err := izmirClient.Muhtarliklar.GetList(ctx)
	if err != nil {
		log.Printf("Muhtarlıklar alınırken hata: %v\n", err)
	} else {
		fmt.Printf("Toplam %d muhtarlık bulundu.\n", muhtarliklar.KayitSayisi)
		if len(muhtarliklar.Kayitlar) > 0 {
			ilkMuhtarlik := "Bilinmiyor"
			if muhtarliklar.Kayitlar[0].Adi != nil {
				ilkMuhtarlik = *muhtarliklar.Kayitlar[0].Adi
			}
			fmt.Printf("İlk Muhtarlık: %s\n", ilkMuhtarlik)
		}
	}
}
