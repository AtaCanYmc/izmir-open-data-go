# Yol Haritası

Bu yol haritası yön gösterir; tarihler veya teslimat taahhütleri içermez. Maddeler öncelik sırasına göredir ve her biri ayrı, küçük bir pull request olarak birleştirilebilecek şekilde planlanmıştır.

## Tamamlananlar

- CBS "önemli yer" yanıtlarının (`onemliyer`, büyük harfli alanlar) doğru çözümlenmesi ([#5](https://github.com/AtaCanYmc/izmir-open-data-go/pull/5)).
- Otopark ve İZBAN sefer saatleri yollarının düzeltilmesi; `Tramvay.GetSeferList` kullanımdan kaldırıldı ([#6](https://github.com/AtaCanYmc/izmir-open-data-go/pull/6)).
- CI biçimlendirme (gofmt) hatasının giderilmesi ([#2](https://github.com/AtaCanYmc/izmir-open-data-go/pull/2)).

## Öncelik 0: Doğruluk

- Tramvay sefer sıklığında ondalıklı `Aralik` değerlerinin çözümlenmesi ([#7](https://github.com/AtaCanYmc/izmir-open-data-go/pull/7), incelemede).
- `Izban.GetTarife` son parametresinin API'nin beklediği `true`/`false` biçiminde gönderilmesi.
- `Eshot.GetYakinDurakList` için koordinat sırasının, `inCoordSys`/`outCoordSys` parametrelerinin ve dizi yanıt tipinin düzeltilmesi.

## Öncelik 1: Güvenilirlik ve kapsam

- İstemcide ortak istek katmanı: hata gövdesi ve `Retry-After` bilgisinin `APIError` içinde taşınması, yanıt boyutu sınırı.
- İsteğe bağlı yeniden deneme (`WithRetry`): 408, 429 ve 5xx yanıtlarında üstel geri çekilme, `context` iptaline uyum.
- Yol parçalarının kaçışlanması ve doğrulanması (`..`, şema ve sorgu enjeksiyonuna karşı).
- JS ve Python SDK'larıyla ortak `specs/api-contract.v1.json` sözleşme testleri.
- Yeni Açık Veri API'si (`acikveriwapi.izmir.bel.tr`) desteği ve İZSU baraj durumunun bu servise taşınması.
- CKAN katalog ve datastore uç noktası; sayfalama için `iter.Seq2` tabanlı yineleyici ve datastore dökümü.
- CSV okumada akış (streaming) desteği, düzensiz satırlar, BOM temizleme ve sayı dönüştürme hatalarının bildirilmesi.
- Eksik modüller: İZUM, İtfaiye, Turuncu Çember, Tuvaletler.
- Eksik ESHOT, Metro ve İklim metotları; `interface{}` döndüren metotların tiplenmesi.
- CBS listeleri için sayfa parametresi ve tüm sayfaları dolaşan yineleyici.
- CI: `-race`, `staticcheck`, `govulncheck`, en düşük ve güncel Go sürümleriyle test, sabitlenmiş Actions sürümleri.

## Komut satırı aracı ve MCP sunucusu

Ana SDK modülü standart kütüphane ile sınırlı kalır. CLI ve MCP, kendi `go.mod` dosyası olan ayrı bir `cmd/` modülünde yer alır; ek bağımlılıklar (Cobra, resmi MCP Go SDK) yalnızca bu modülde kullanılır.

- `izmir` CLI: `get`, `search`, `inspect`, `datastore`, `stats`, `health`, `completion` komutları; `table`, `json`, `ndjson`, `csv` çıktı biçimleri.
- `izmir-mcp` sunucusu: varsayılan olarak STDIO, isteğe bağlı Streamable HTTP; salt okunur araçlar ve yanıt boyutu sınırları.
- GoReleaser ile Linux, macOS ve Windows ikili dosyaları; Homebrew formülü.

## Öncelik 2 ve sonrası

- Belgelerin JS ve Python SDK'larıyla aynı yapıya getirilmesi (`docs/CLIENT.md`, `docs/CLI.md`, `docs/MCP.md`, `README.en.md`, paket `doc.go` dosyaları).
- Bulanık (fuzz) testler, performans ölçümleri ve gece çalışan canlı API testleri.
- Önbellek, GeoJSON dışa aktarımı gibi ek özellikler yalnızca kullanıcı talebi olursa ele alınır.
