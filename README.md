<p align="center">
  <img src="https://raw.githubusercontent.com/AtaCanYmc/izmir-open-data-py/main/assets/logo.png" width="300" alt="Izmir Open Data Logo">
</p>

<h1 align="center">İzmir Open Data · Go İstemcisi</h1>

<p align="center">
  <i>İzmir Büyükşehir Belediyesi Açık Veri Portalı ve Open API servisleri için modern, Clean Architecture prensiplerine uygun, tip güvenli (Type-safe) Go istemcisi.</i>
</p>

<p align="center">
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml">
    <img src="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml/badge.svg" alt="CI">
  </a>
  <a href="https://go.dev">
    <img src="https://img.shields.io/badge/Go-1.25+-00ADD8.svg?logo=go&logoColor=white" alt="Go 1.25+">
  </a>
  <a href="https://pkg.go.dev/github.com/AtaCanYmc/izmir-open-data-go">
    <img src="https://pkg.go.dev/badge/github.com/AtaCanYmc/izmir-open-data-go.svg" alt="Go Reference">
  </a>
  <a href="https://goreportcard.com/report/github.com/AtaCanYmc/izmir-open-data-go">
    <img src="https://goreportcard.com/badge/github.com/AtaCanYmc/izmir-open-data-go" alt="Go Report Card">
  </a>
</p>

---

## 🚀 Özellikler

- **Clean Architecture:** `core`, `client` ve `endpoints` modüllerinin birbirinden bağımsız, test edilebilir yapısı.
- **%100 Tip Güvenliği:** Python versiyonundaki Pydantic modellerinin eksiksiz Go Struct karşılıkları ve tanımlanmış JSON tagleri.
- **Bağlam (Context) Desteği:** Her fonksiyon `context.Context` desteği sunarak, isteklerin iptal edilebilir (cancellable) ve zaman aşımı (timeout) yönetilebilir olmasını sağlar.
- **Kapsamlı Kapsama Alanı:** ESHOT, İZBAN, Metro, Vapur, BİSİM, İZSU, Otopark, Etkinlikler, Hal Fiyatları ve daha birçok servisi barındıran ~30 endpoint desteği.
- **Asenkron Geliştirmeye Uygun:** Go'nun goroutine yapısıyla yüksek performanslı, non-blocking çoklu istek senaryolarında kusursuz çalışır.

## 📦 Kurulum

Projenizi Go modülleri (`go mod`) kullanarak yönetiyorsanız, bu paketi doğrudan projenize indirebilirsiniz:

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

## 📖 Temel Kullanım

Mevcut tüm endpointleri bünyesinde barındıran tek bir Facade nesnesi (`izmir.Izmir`) ile API'yi kolayca kullanabilirsiniz.

```go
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

	// Hastaneler Listesini Getir
	hastaneler, err := izmirClient.Saglik.GetHastanelerList(ctx)
	if err != nil {
		log.Fatalf("Hata: %v", err)
	}
	fmt.Printf("İzmir genelinde %d hastane verisi çekildi.\n", hastaneler.KayitSayisi)

	// BİSİM İstasyonlarını Getir
	istasyonlar, err := izmirClient.Bisim.GetIstasyonList(ctx)
	if err != nil {
		log.Fatalf("Hata: %v", err)
	}
	fmt.Printf("BİSİM İstasyonları sayısı: %d\n", istasyonlar.KayitSayisi)
}
```

> Kendi Go projenize daha derinlemesine entegre etme adımları ve mimari yapı için [Entegrasyon Rehberine (docs/integration.md)](docs/integration.md) göz atın.

## 🧪 Testler ve Geliştirme

Proje `httptest.Server` aracılığıyla mock (sahte sunucu) kullanılarak, canlı sunucuları yormadan yüksek doğrulukla test edilebilir yapıda tasarlanmıştır:

```bash
# Projedeki tüm birim testlerini (unit test) çalıştırır
go test -v ./...
```

## 📄 Lisans

Bu proje, Python versiyonunda olduğu gibi **Apache License 2.0** altında lisanslanmıştır. Daha fazla bilgi için proje kök dizinindeki `LICENSE` dosyasına bakabilirsiniz.
