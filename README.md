# İzmir Open Data - Go Library

Açık Veri Portalı ve İzmir Büyükşehir Belediyesi tarafından sağlanan halka açık API'leri kullanarak İzmir ile ilgili verilere erişim sağlayan, Clean Architecture prensiplerine uygun, test edilebilir ve idiomatic bir Go kütüphanesidir.

Bu proje, orijinal Python kütüphanesinin (`izmir-open-data-py`) Go dilindeki tam uyarlamasıdır.

## Kurulum

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

## Kullanım

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
	// İstemciyi başlatın
	client := core.NewClient()
	
	// İlgili modülü başlatın (örneğin ESHOT)
	eshot := endpoints.NewEshotEndpoint(client)
	
	// API çağrısı yapın
	ctx := context.Background()
	buses, err := eshot.GetDuragaYaklasanOtobusList(ctx, 123)
	if err != nil {
		log.Fatalf("Hata: %v", err)
	}
	
	for _, bus := range buses {
		fmt.Printf("Otobüs: %s, Kalan Durak: %d\n", bus.HatAdi, bus.KalanDurakSayisi)
	}
}
```

## Modüller

Kütüphane içerisinde İzmir Büyükşehir Belediyesi'nin sunduğu tüm endpointler modüler olarak bulunmaktadır:
- **Ulaşım:** ESHOT, İZSU, İZBAN, Metro, Vapur, Tramvay, Bisim vb.
- **Coğrafi:** Coğrafi yerler, plajlar, parklar vb.
- **Hizmetler:** Sağlık kurumları, eğitim kurumları, toplanma alanları vb.

## Lisans
MIT License
