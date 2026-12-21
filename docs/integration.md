# Go Projelerine Entegrasyon

## Kurulum ve istemci oluşturma

Go 1.25.1 veya üzeri gerekir. Modülü projenize ekleyin:

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

`izmir.New` bütün endpoint gruplarını içeren istemciyi oluşturur:

```go
api := izmir.New()
```

API anahtarı gerekiyorsa istemci oluşturulurken `client.WithAPIKey` seçeneğini verin. Bu seçenek `client.Get` ile yapılan JSON isteklerine Bearer yetkilendirme başlığı ekler:

```go
api := izmir.New(client.WithAPIKey("API_KEY"))
```

## Context ve zaman aşımı

Endpoint metotları ilk parametre olarak `context.Context` alır. Varsayılan HTTP istemcisinin zaman aşımı 30 saniyedir. Zaman aşımı uygulamak için çağrıya bir deadline içeren context geçin:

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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	api := izmir.New()
	eczaneler, err := api.Eczaneler.GetNobetciList(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d nöbetçi eczane\n", len(eczaneler))
}
```

## Tek endpoint kullanımı

Tüm endpoint gruplarını oluşturmak istemiyorsanız `client.Client` ve ihtiyacınız olan endpoint yapıcısını doğrudan kullanabilirsiniz:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
	ctx := context.Background()
	apiClient := client.NewClient()
	eczanelerEndpoint := endpoints.NewEczanelerEndpoint(apiClient)

	eczaneler, err := eczanelerEndpoint.GetList(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d eczane\n", len(eczaneler))
}
```

## HTTP istemcisini özelleştirme ve test

`client.WithHTTPClient` özel bir HTTP istemcisi sağlar. Aşağıdaki test, Eczaneler endpoint'ini bir `httptest.Server` ile çalıştırır:

```go
package integration_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

func TestEczaneGetList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`[{"Adi":"Örnek Eczane","Bolge":"Konak"}]`)); err != nil {
			t.Errorf("yanıt yazılamadı: %v", err)
		}
	}))
	defer server.Close()

	api := izmir.New(client.WithHTTPClient(server.Client()))
	api.Client.BaseURL = server.URL

	eczaneler, err := api.Eczaneler.GetList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(eczaneler) != 1 || eczaneler[0].Adi != "Örnek Eczane" {
		t.Fatalf("beklenmeyen eczane yanıtı: %+v", eczaneler)
	}
}
```

`BaseURL` yalnızca temel JSON API isteklerinin adresini değiştirir. CKAN istekleri `CKANBaseURL` ve `CKANDumpBaseURL`, yeni Açık Veri API'si (`acikveriwapi.izmir.bel.tr`) istekleri `OpenDataBaseURL` alanını kullanır; testte bu alanları da sahte sunucuya yönlendirin. CSV endpoint'leri sabit kaynak adresleri kullanabilir. Bu istekleri testte yakalamak için `BaseURL` yerine özel bir `HTTPClient` veya `RoundTripper` yapılandırın.

## Yanıt ve hata yönetimi

Endpoint metotları yanıt verisini ve `error` döndürür. Akış metotları kayıt ve hata çiftlerini sırayla verir. HTTP durum kodu 400 veya üzerindeyse tüm veri kaynakları için `*core.APIError` döner. Tipli CSV metotlarında bozuk bir değer veya başlıkta bulunmayan bir sütun, satır ve sütun adıyla hata oluşturur. Başarılı bir HTTP yanıtında CKAN API'sinin `success: false` bildirmesi `*core.CKANError`, yeni Açık Veri API'sinin `ok: false` bildirmesi ise `*core.APIError` oluşturur. Uygulama kodunda her çağrının hatasını kontrol edin.

`*core.APIError` şu alanları taşır:

- `StatusCode` ve `Message`: HTTP durum kodu ve hata mesajı (örneğin `404 Not Found` veya Açık Veri API hata mesajı).
- `URL`: başarısız olan isteğin adresi.
- `Body`: yanıt gövdesinin ilk 4 KiB'ı. Servisler hatanın nedenini çoğunlukla burada açıklar, örneğin `{"Message":"Lutfen gecerli parametre giriniz."}`.
- `RetryAfter`: sunucu `Retry-After` başlığı gönderdiyse beklenmesi istenen süre, yoksa sıfır.

```go
var apiErr *core.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests {
	time.Sleep(apiErr.RetryAfter)
}
```

### Yeniden deneme

Yeniden deneme varsayılan olarak kapalıdır. `client.WithRetry` ile açın:

```go
iz := izmir.New(client.WithRetry(client.RetryPolicy{
	MaxRetries: 3,
	BaseDelay:  500 * time.Millisecond,
	MaxDelay:   10 * time.Second,
}))
```

- Ağ hatalarından ve 408, 429, 500, 502, 503, 504 yanıtlarından sonra istek tekrarlanır. Diğer 4xx yanıtları ve çözümleme hataları hemen döner.
- Bekleme süresi her denemede ikiye katlanan bir üst sınır içinde rastgele seçilir ve `MaxDelay` değerini aşmaz.
- Sunucu `Retry-After` gönderirse o süre beklenir. Bu süre `MaxDelay` değerinden uzunsa hata beklemeden döner.
- `context` iptal edildiğinde veya süresi dolduğunda yeni deneme yapılmaz. Dönen hata, son istek hatasıyla birlikte bağlam hatasını da korur. `errors.Is(err, context.Canceled)` veya `errors.Is(err, context.DeadlineExceeded)` ile iptal nedenini, `errors.As` ile varsa son `*core.APIError` bilgisini kontrol edebilirsiniz. Bağlam geçerliyken deneme hakkı tükenirse son istek hatası döner.
- `http.Client.Timeout` her denemeye ayrı uygulanır. Toplam süreyi sınırlamak için `context.WithTimeout` kullanın.

Yanıt boyutunu sınırlamak için `client.WithMaxResponseBytes(n)` kullanın. JSON yanıtlarının tamamı, sonundaki boşluklar dahil, çözümlemeden önce okunur. Sınırı aşan başarılı HTTP yanıtları `client.ErrResponseTooLarge` hatasıyla sonuçlanır. JSON değerinden sonra ikinci bir değer veya geçersiz veri bulunması çözümleme hatasıdır. CSV akışlarında sınır okunan baytlara uygulanır. HTTP hata yanıtlarında hata gövdesinin ilk 4 KiB'ı saklanır. Varsayılan değer sıfırdır ve boyut sınırı uygulanmaz.

## Büyük CSV dosyalarını akışla okuma

Bazı CSV kaynakları büyüktür. Örneğin ESHOT hat güzergahları dosyası yaklaşık 13 MB'tır ve 570.000 satır içerir. `Eshot.AllHatGuzergahlari` ve `Eshot.AllHareketSaatleri`, satırları dosyanın tamamını belleğe almadan tek tek verir:

```go
for nokta, err := range izmirClient.Eshot.AllHatGuzergahlari(ctx) {
	if err != nil {
		return err
	}
	if nokta.HatNo == 5 {
		// ...
	}
}
```

Döngüden erken çıkmak indirmeyi kapatır. İlk hata bir kez döner ve döngüyü bitirir. Diğer CSV kaynakları için `client.StreamCSV(ctx, api.Client, url, delimiter)` satırları başlığa göre anahtarlanmış `map[string]string` olarak verir. `client.GetCSV` ise aynı satırları bir dilimde toplar.

CSV okuyucu UTF-8 BOM işaretini başlıktan kaldırır, kısa satırlardaki eksik alanları boş metinle doldurur ve başlığı aşan alanları yok sayar. Ayraç kaynak dosyaya göre seçilmelidir. Çoğu dosya noktalı virgül (`';'`), hava kalitesi istasyonları, Metro durak mesafeleri ve Çiğli tramvay durak mesafeleri dosyaları virgül (`','`) kullanır.

## CKAN sayfalama ve bellek kullanımı

`SearchDatastore[T]` tek sayfa döndürür. `Limit` ve `Offset` değerleri negatif olamaz; sıfır limit portalın varsayılan boyutunu kullanır. Yanıtın `Total` alanı geçerli bir toplam içermelidir. Sunucu daha küçük sayfalar döndürebilir, bu nedenle `AllDatastoreRecords[T]` sonraki sayfanın ofsetini gerçekten dönen kayıt sayısı kadar artırır. Sonuç nesnesi `null` ise veya toplam, ofset ve limit bilgileri kayıtlarla tutarsızsa hata döner.

Yineleyici sıfır limit için 100 kayıt ister ve varsayılan olarak `_id asc` sıralamasını kullanır. Özel sıralamaya benzersiz kayıt kimliği son ölçüt olarak eklenir. Örneğin `Sort: "ILCE desc"` ile sorgu `ILCE desc, _id asc` sıralamasını kullanır. Böylece değişmeyen bir veri tablosunda eşit değerli kayıtların sayfalar arasındaki sırası belirlenir. Sorgular veri tablosunun anlık görüntüsünü sabitlemediği için eşzamanlı ekleme, silme veya güncellemeler sayfalama sonucunu etkileyebilir.

`context` iptal edildiğinde yineleyici, belleğe alınmış sayfanın sonraki kayıtlarını vermeden `context.Canceled` veya `context.DeadlineExceeded` hatasını döndürür. Döngüden erken çıkmak yeni sayfa isteğini engeller. Normal şekilde toplam sayıya ulaşılmışsa boş kayıt kümesi başarılıdır; henüz toplama ulaşılmamışken boş sayfa alınması hata olarak bildirilir.

`AllDatastoreRecords[T]` yalnızca bir sayfayı bellekte tutar. Büyük tabloların tamamını JSON olarak alan `CKAN.DumpDatastore` ise tablonun tüm kayıtlarını ve alan bilgilerini bellekte saklar. Büyük veri kümelerinde sayfalı yineleyiciyi kullanın; isteğe bağlı yanıt boyutu sınırı her HTTP yanıtı için ayrı uygulanır.
