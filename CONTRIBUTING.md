# Katkıda Bulunma

Hata bildirimleri ve iyileştirme önerileri için GitHub Issues kullanabilirsiniz. Kod değişiklikleri için küçük kapsamlı bir pull request açın ve değişikliğin gerekçesini açıklayın.

## Depo yapısı

```text
izmir.go     Izmir istemcisi ve New kurucusu
client/      HTTP katmanı: Open API, Açık Veri API, CKAN, CSV
core/        Ortak modeller, APIError ve CKANError
endpoints/   Servis grupları ve birim testleri
cmd/         Ayrı modül: izmir CLI ve izmir-mcp
site/        Ayrı modül: GitHub Pages sitesi
docs/        Belgeler (sitenin de kaynağı)
tests/       Sözleşme testleri ve canlı API testleri
```

## Geliştirme

- Proje Go 1.25.1 kullanır ve standart kütüphane dışında bağımlılık eklemez.
- Go kodunu `gofmt` ile biçimlendirin.
- Göndermeden önce `make ci` komutunu çalıştırın. Bu komut biçimlendirme, `go vet`, kısa testler ve örnek derlemesini doğrular.
- Canlı API testleri dış servislere istek gönderir; normal doğrulama için `go test -short ./...` kullanın.

## Belgeler ve site

Site, `docs/` altındaki Markdown dosyalarından üretilir ve `main` dalına birleşen değişikliklerle yayımlanır. Yerelde görmek için:

```bash
make site
open site/dist/index.html
```

`make site-test` kırık bağlantıları, menüye eklenmemiş belgeleri ve `docs/endpoints.md` içinde eksik kalan metotları bulur. Ana sayfadaki haritayı güncel ESHOT verisiyle yeniden çizmek için `site` dizininde `go run ./routemap` komutunu çalıştırın.
