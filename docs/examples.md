# Örnekler

Bu sayfadaki programların hepsi tek başına çalışır ve canlı servislere istek gönderir.

## Temel kullanım

Depoda bulunan örnek uygulama `examples/temel_kullanim/main.go` dosyasındadır. Hastaneleri, nöbetçi eczaneleri ve muhtarlıkları sorgular.

Depo kök dizininden çalıştırın:

```bash
go run ./examples/temel_kullanim
```

Alternatif olarak Make hedefini kullanın:

```bash
make run-example
```

Örnek canlı API'lere istek gönderir. Dönen kayıt sayıları ve alan değerleri API verisine ve çağrı anındaki erişilebilirliğe bağlıdır. Kodun tamamı için [`main.go`](../examples/temel_kullanim/main.go) dosyasına bakın.

## Baraj su durumu

İZSU'nun yeni Açık Veri API'sinden son günün baraj doluluk oranlarını okuyun. Doluluk oranı yüzde cinsindedir.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	api := izmir.New()
	durum, err := api.Izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})
	if err != nil {
		log.Fatal(err)
	}

	for _, baraj := range durum.Data {
		if baraj.DamWellFacility.Name != nil {
			fmt.Printf("%s: %.2f%%\n", *baraj.DamWellFacility.Name, baraj.OccupancyRate)
		}
	}
}
```

Belirli bir yılın tüm kayıtları için `endpoints.IzsuBarajSuDurumuOptions{Yil: 2025}` seçeneğini kullanın.

## ESHOT güzergahlarını akışla okuma

Belirli bir hattın güzergah noktalarını dosyanın tamamını belleğe yüklemeden işleyin.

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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	api := izmir.New()
	sayi := 0
	for nokta, err := range api.Eshot.AllHatGuzergahlari(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		if nokta.HatNo == 5 {
			sayi++
		}
	}
	fmt.Printf("5 numaralı hat için %d güzergah noktası\n", sayi)
}
```

## Yüksek hacimli akışlarda eşzamanlı işleme

`AllHatGuzergahlari` veya `endpoints.AllDatastoreRecords[T]` yineleyicilerini sabit boyutlu bir işçi havuzuyla birleştirerek bellek kullanımını sınırlı tutabilirsiniz:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	api := izmir.New()
	jobs := make(chan endpoints.EshotHatGuzergah, 256)
	var processed atomic.Int64

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				processed.Add(1)
			}
		}()
	}

	for row, err := range api.Eshot.AllHatGuzergahlari(ctx) {
		if err != nil {
			close(jobs)
			wg.Wait()
			log.Fatal(err)
		}
		jobs <- row
	}
	close(jobs)
	wg.Wait()
	fmt.Printf("Toplam %d satır işlendi\n", processed.Load())
}
```
