# Go Projelerine Entegrasyon Rehberi

`izmir-open-data-go` paketini mevcut veya yeni bir Go projesine dahil etmek için ihtiyacınız olan adımlar ve mimari yapı bilgileri bu rehberde açıklanmıştır.

## 1. Paketi Yükleme

Projenizin ana dizininde aşağıdaki komutu çalıştırarak paketi modülünüze dahil edin:

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

## 2. İstemci (Client) Başlatma

Kütüphane, **Clean Architecture** kurallarına uygun modüler bir yapıya sahiptir. Paketi entegre etmenin en kolay yolu, projede sağlanan `izmir.New()` Facade fonksiyonunu kullanmaktır:

```go
import (
	"github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/client"
)

// Varsayılan ayarlarla başlatmak
izmirClient := izmir.New()

// Özel API Key ve ayarlar ile başlatmak (Gerekiyorsa)
customClient := izmir.New(
    client.WithAPIKey("sizin-api-anahtariniz"),
)
```

## 3. Context (Bağlam) Yönetimi

Tüm endpoint metodları ilk parametre olarak `context.Context` alır. Bu, uygulamanızın (örneğin bir Web Sunucusu) istekleri iptal edebilmesine veya onlara bir zaman aşımı (Timeout) uygulayabilmesine imkân verir.

**Timeout ile Kullanım Örneği:**
```go
ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
defer cancel() // 5 saniye dolunca istek arka planda iptal edilir

// 5 saniye içinde cevap gelmezse err değişkenine timeout hatası düşer
eczaneListesi, err := izmirClient.Eczaneler.GetNobetciList(ctx)
if err != nil {
    // Hatayı yönetin
}
```

## 4. Bağımsız Paketleri (Endpoints) Doğrudan Kullanma

Eğer tüm servisleri hafızaya almak istemiyorsanız (ki Go için çok da önemli bir yük değildir), sadece ihtiyacınız olan uç noktayı (endpoint) `client` modülü aracılığıyla ayağa kaldırabilirsiniz:

```go
import (
	"context"
	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
    // Sadece Core Client'i başlat
    c := client.NewClient()

    // Sadece Ulaşım (Eshot) servisini oluştur
    eshot := endpoints.NewEshotEndpoint(c)

    ctx := context.Background()
    sonuclar, _ := eshot.GetDuragaYaklasanOtobusList(ctx, 12345)
}
```

## 5. Mock ve Birim Testleri (Unit Testing)

Kendi uygulamanızın iş mantığını (Business Logic) test ederken İzmir Açık Veri API'lerine gerçekten ağ isteği atmak yerine `httptest.Server` kullanarak `client.Client`'i mock'layabilirsiniz:

```go
import (
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/AtaCanYmc/izmir-open-data-go/client"
    "github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func TestBenimUygulamam(t *testing.T) {
    // Sahte (Mock) İzmir API Sunucusu
    mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`[{"Adi": "Mock Eczane", "Bolge": "Konak"}]`))
    }))
    defer mockServer.Close()

    // Client'i mock sunucu adresiyle başlat
    c := client.NewClient(client.WithHTTPClient(mockServer.Client()))
    c.BaseURL = mockServer.URL + "/"

    // Eczane endpointine bağlan
    eczaneler := endpoints.NewEczanelerEndpoint(c)
    
    // Uygulama mantığınızı test edin...
}
```
