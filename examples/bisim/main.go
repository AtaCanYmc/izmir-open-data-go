package main

import (
	"context"
	"fmt"
	"log"

	"github.com/AtaCanYmc/izmir-open-data-go"
)

func main() {
	// API İstemcisini oluştur
	izmirClient := izmir.New()

	ctx := context.Background()

	// Bisim istasyonlarını getir
	fmt.Println("Bisim istasyonları getiriliyor...")
	istasyonlar, err := izmirClient.Bisim.GetIstasyonList(ctx)
	if err != nil {
		log.Fatalf("Hata: %v", err)
	}

	fmt.Printf("Toplam %d istasyon bulundu.\n", istasyonlar.KayitSayisi)
	if len(istasyonlar.Kayitlar) > 0 {
		istasyon := istasyonlar.Kayitlar[0]
		adi := "Bilinmiyor"
		if istasyon.Adi != nil {
			adi = *istasyon.Adi
		}
		fmt.Printf("İlk istasyon: %s\n", adi)
	}
}
