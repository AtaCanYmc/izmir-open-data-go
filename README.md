<p align="center"><img src="assets/routes.svg" width="960" alt="İzmir Körfezi çevresindeki ESHOT hatları, 200 numaralı havalimanı hattı turuncu"></p>

<h1 align="center">İzmir Open Data Go</h1>

<p align="center">İzmir Büyükşehir Belediyesi açık veri servisleri için dış bağımlılığı olmayan Go SDK'sı, komut satırı aracı ve MCP sunucusu.</p>

<p align="center">
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml"><img src="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/releases/latest"><img src="https://img.shields.io/github/v/release/AtaCanYmc/izmir-open-data-go" alt="Son sürüm"></a>
  <a href="https://pkg.go.dev/github.com/AtaCanYmc/izmir-open-data-go"><img src="https://pkg.go.dev/badge/github.com/AtaCanYmc/izmir-open-data-go.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AtaCanYmc/izmir-open-data-go" alt="Apache 2.0"></a>
</p>

<p align="center">
  <a href="https://atacanymc.com.tr/izmir-open-data-go/">Web sitesi</a> ·
  <a href="docs/integration.md">Kılavuz</a> ·
  <a href="docs/endpoints.md">Metotlar</a> ·
  <a href="README.en.md">English</a>
</p>

Tek bir istemciyle ESHOT, metro, İZBAN ve vapur seferlerine, baraj doluluğuna, nöbetçi eczanelere, otoparklara ve belediyenin veri kataloğuna ulaşırsınız. 35 servis grubunun hepsi tipli Go yapıları döndürür. Üstteki harita da SDK ile okunan ESHOT güzergahlarından [çizildi](site/routemap/main.go).

## Kurulum

Go 1.25.1 veya üzeri gerekir.

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

## İlk istek

Barajların son doluluk oranları:

```go
package main

import (
	"context"
	"fmt"
	"log"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
	api := izmir.New()
	durum, err := api.Izsu.GetBarajSuDurumu(context.Background(), endpoints.IzsuBarajSuDurumuOptions{})
	if err != nil {
		log.Fatal(err)
	}
	for _, baraj := range durum.Data {
		if ad := baraj.DamWellFacility.Name; ad != nil {
			fmt.Printf("%-30s %%%.2f\n", *ad, baraj.OccupancyRate)
		}
	}
}
```

24 Aralık 2026 çıktısı:

```text
Tahtalı Barajı                 %38.77
Balçova Barajı                 %32.17
Ürkmez Barajı                  %63.61
Gördes Barajı                  %25.97
Alaçatı Kutlu Aktaş Barajı     %55.94
```

## Büyük dosyaları akışla okuyun

ESHOT güzergah dosyası 572.164 satırdır. `AllHatGuzergahlari` satırları indirdikçe verir ve en fazla 4 MiB bellek kullanır; aynı dosyayı `GetHatGuzergahlari` ile tek seferde almak 58 MiB ister.

```go
for nokta, err := range api.Eshot.AllHatGuzergahlari(ctx) {
	if err != nil {
		return err
	}
	if nokta.HatNo == 200 {
		fmt.Println(nokta.Enlem, nokta.Boylam)
	}
}
```

CKAN tablolarında aynı işi `endpoints.AllDatastoreRecords[T]` yapar ve sayfaları kendisi dolaşır.

## Hatalara hazırlanın

Yeniden deneme varsayılan olarak kapalıdır. Açtığınızda ağ hataları ile 408, 429 ve geçici 5xx yanıtları artan beklemeyle tekrarlanır:

```go
api := izmir.New(client.WithRetry(client.RetryPolicy{MaxRetries: 3}))

_, err := api.Eczaneler.GetNobetciList(ctx)
var apiErr *core.APIError
if errors.As(err, &apiErr) {
	log.Printf("%d %s: %s", apiErr.StatusCode, apiErr.URL, apiErr.Body)
}
```

Zaman aşımı, yanıt boyutu sınırı, günlükleme ve test için [entegrasyon kılavuzuna](docs/integration.md) bakın.

## Veriler nereden geliyor

| Kaynak | Örnek veriler |
| :--- | :--- |
| Open API | Yaklaşan otobüsler, nöbetçi eczaneler, sağlık ve kamu kurumları |
| Açık Veri API | Baraj su durumu, su kalite raporları, askıda fatura |
| CKAN | Veri kataloğu, otopark ücretleri, trafik ölçümleri |
| CSV dosyaları | ESHOT hatları, durakları, güzergahları ve hareket saatleri |

<img src="assets/architecture.svg" alt="Mimari: uygulama, izmir.New, endpoint grupları ve paylaşılan istemci üzerinden dört veri kaynağına istek" width="960">

## CLI ve MCP sunucusu

İki araç da ayrı [`cmd/`](cmd/README.md) modülündedir, böylece SDK bağımlılıksız kalır. Linux, macOS ve Windows için hazır dosyalar [son sürüm sayfasındadır](https://github.com/AtaCanYmc/izmir-open-data-go/releases/latest); her arşivde iki araç da bulunur. Terminalden kurulum için [kurulum adımlarına](docs/CLI.md#installation) bakın.

Go ile kaynaktan da kurabilirsiniz:

```bash
git clone https://github.com/AtaCanYmc/izmir-open-data-go
cd izmir-open-data-go/cmd
go install ./izmir ./izmir-mcp
```

Kurduktan sonra:

```bash
izmir search otopark --rows 3
izmir get metro/istasyonlar --select Adi,Enlem,Boylam --format csv
```

MCP sunucusu Docker ile kurulum yapmadan da çalışır:

```bash
docker run --rm -i ghcr.io/atacanymc/izmir-open-data-go:latest
```

Ayrıntılar: [CLI başvurusu](docs/CLI.md), [MCP kılavuzu](docs/MCP.md).

## Belgeler

| Belge | İçerik |
| :--- | :--- |
| [Entegrasyon](docs/integration.md) | Context, yeniden deneme, hata yönetimi, akış, sayfalama ve test |
| [Metotlar](docs/endpoints.md) | Bütün servisler ve imzalar |
| [Örnekler](docs/examples.md) | Çalıştırılabilir programlar |
| [client paketi](docs/CLIENT.md) | İstemci seçenekleri ve ETag önbelleği (İngilizce) |
| Geçiş notları | [v0.3.0](docs/migration-v0.3.0.md), [v0.2.0](docs/migration-v0.2.0.md) |
| Proje | [Katkı rehberi](CONTRIBUTING.md), [yol haritası](ROADMAP.md), [güvenlik](SECURITY.md), [değişiklikler](CHANGELOG.md) |

Aynı veri diğer dillerde: [Python](https://github.com/AtaCanYmc/izmir-open-data-py), [TypeScript](https://github.com/AtaCanYmc/izmir-open-data-js).

## Lisans

[Apache License 2.0](LICENSE)
