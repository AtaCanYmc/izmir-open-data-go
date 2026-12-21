# Katkıda Bulunma

Hata bildirimleri ve iyileştirme önerileri için GitHub Issues kullanabilirsiniz. Kod değişiklikleri için küçük kapsamlı bir pull request açın ve değişikliğin gerekçesini açıklayın.

## Geliştirme

- Proje Go 1.25.1 kullanır ve standart kütüphane dışında bağımlılık eklemez.
- Go kodunu `gofmt` ile biçimlendirin.
- Göndermeden önce `make ci` komutunu çalıştırın. Bu komut biçimlendirme, `go vet`, kısa testler ve örnek derlemesini doğrular.
- Canlı API testleri dış servislere istek gönderir; normal doğrulama için `go test -short ./...` kullanın.
