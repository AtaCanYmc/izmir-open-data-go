<p align="center">
  <img src="https://raw.githubusercontent.com/AtaCanYmc/izmir-open-data-py/main/assets/logo.png" width="300" alt="İzmir Open Data">
</p>

<h1 align="center">İzmir Open Data Go İstemcisi</h1>

<p align="center">İzmir Büyükşehir Belediyesi açık veri servisleri için standart kütüphane tabanlı Go SDK, CLI ve MCP sunucusu.</p>

<p align="center">
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml">
    <img src="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml/badge.svg" alt="CI">
  </a>
  <a href="https://go.dev">
    <img src="https://img.shields.io/badge/Go-1.25.1+-00ADD8.svg?logo=go&logoColor=white" alt="Go 1.25.1+">
  </a>
  <a href="https://pkg.go.dev/github.com/AtaCanYmc/izmir-open-data-go">
    <img src="https://pkg.go.dev/badge/github.com/AtaCanYmc/izmir-open-data-go.svg" alt="Go Reference">
  </a>
  <a href="README.en.md">
    <img src="https://img.shields.io/badge/lang-English-blue.svg" alt="English">
  </a>
</p>

## Genel Bakış

`izmir.New` tek bir istemci üzerinden 35 servis grubuna erişim sağlar. Ana SDK modülü Go standart kütüphanesi dışında bağımlılık kullanmaz ve Go 1.25.1 veya üzeri gerektirir. İstek metotları `context.Context` alır. Komut satırı aracı (`izmir`) ve salt okunur MCP sunucusu (`izmir-mcp`) ayrı bir [`cmd/`](cmd/README.md) modülünde yer alır.

## İçindekiler

- [Hızlı Başlangıç](#hızlı-başlangıç)
- [API ve Mimari](#api-ve-mimari)
- [Depo Yapısı](#depo-yapısı)
- [CLI ve MCP Sunucusu](#cli-ve-mcp-sunucusu)
- [Test ve Geliştirme](#test-ve-geliştirme)
- [Belgeler](#belgeler)
- [Lisans](#lisans)

## Hızlı Başlangıç

Modülü projenize ekleyin:

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

Hastane kayıtlarını listeleyin:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	api := izmir.New()
	hastaneler, err := api.Saglik.GetHastanelerList(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d hastane kaydı alındı\n", hastaneler.KayitSayisi)
}
```

## API ve Mimari

`izmir.New` tüm endpoint gruplarını aynı `client.Client` örneğiyle oluşturur. `client` paketi dört veri kaynağına yapılan istekleri yönetir.

```mermaid
flowchart LR
    app["Uygulama"] --> facade["izmir.New"]
    facade --> endpoints["Endpoint grupları"]
    endpoints --> client["client.Client"]
    client --> openapi["Open API"]
    client --> opendata["Açık Veri API"]
    client --> ckan["CKAN"]
    client --> csv["CSV"]
```

| Veri kaynağı | Kullanım örnekleri |
| :--- | :--- |
| Open API | Hastaneler, eczaneler, canlı ulaşım verileri |
| Açık Veri API | Baraj su durumu, su kalite raporları, askıda fatura |
| CKAN | Veri kataloğu, sayfalı datastore sorguları, tablo indirme |
| CSV | ESHOT güzergahları, hareket saatleri, durak mesafeleri |

Büyük ESHOT CSV dosyaları `AllHatGuzergahlari` ve `AllHareketSaatleri` ile satır satır okunabilir. CKAN tablolarında `endpoints.AllDatastoreRecords[T]` sayfaları otomatik dolaşır. Zaman aşımı, isteğe bağlı yeniden deneme ve yanıt boyutu sınırı için [entegrasyon rehberine](docs/integration.md) bakın.

Endpoint grup ve metotlarının tam listesi için [endpoint kataloğuna](docs/endpoints.md) bakın.

## Depo Yapısı

```text
.
├── client/                  # HTTP istemci katmanı (Open API, Açık Veri API, CKAN, CSV)
├── core/                    # Ortak modeller ve APIError / CKANError tipleri
├── endpoints/               # 35 servis grubu ve birim testleri
├── cmd/                     # Bağımsız Go modülü: izmir CLI ve izmir-mcp sunucusu
├── docs/                    # Rehberler ve referans belgeleri
├── examples/temel_kullanim/ # Derlenebilir örnek uygulama
├── tests/                   # Canlı API ve entegrasyon testleri
└── izmir.go                 # Ana Izmir cephesi ve New kurucusu
```

## CLI ve MCP Sunucusu

`cmd/` modülü ana kütüphaneyi bağımlılıksız tutmak için ayrı bir `go.mod` kullanır.

```bash
cd cmd
go run ./izmir health
go run ./izmir search otopark --format table
go run ./izmir-mcp
```

### Docker ile Hızlı Başlangıç (GHCR)

```bash
docker pull ghcr.io/atacanymc/izmir-open-data-go:main
docker run --rm -i ghcr.io/atacanymc/izmir-open-data-go:main
docker run --rm -p 8080:8080 ghcr.io/atacanymc/izmir-open-data-go:main --http :8080
```

Komutlar ve çıktı biçimleri için [CLI referansına](docs/CLI.md), STDIO ve Streamable HTTP kurulumu için [MCP belgesine](docs/MCP.md) bakın.

## Test ve Geliştirme

Canlı API testleri dışındaki birim testlerini çalıştırın:

```bash
go test -short -race ./...
```

CI kontrollerini yerel olarak çalıştırmak için:

```bash
make ci
```

`cmd/` modülü testleri:

```bash
cd cmd && go test -race ./...
```

## Belgeler

- [Entegrasyon rehberi](docs/integration.md)
- [Endpoint kataloğu](docs/endpoints.md)
- [CLI referansı](docs/CLI.md)
- [MCP sunucusu](docs/MCP.md)
- [Örnek uygulama](docs/examples.md)
- [v0.2.0 geçiş notları](docs/migration-v0.2.0.md)
- [Katkı rehberi](CONTRIBUTING.md)
- [Güvenlik politikası](SECURITY.md)
- [Yol haritası](ROADMAP.md)

## Lisans

Apache License 2.0. Ayrıntılar için [`LICENSE`](LICENSE) dosyasına bakın.
