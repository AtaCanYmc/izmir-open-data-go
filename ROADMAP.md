# Yol Haritası

Bu yol haritası yön gösterir; tarihler veya teslimat taahhütleri içermez. Maddeler öncelik sırasına göredir ve her biri ayrı, küçük bir pull request olarak birleştirilebilecek şekilde planlanmıştır.

## Tamamlananlar

- CBS "önemli yer" yanıtlarının (`onemliyer`, büyük harfli alanlar) doğru çözümlenmesi ([#5](https://github.com/AtaCanYmc/izmir-open-data-go/pull/5)).
- Otopark ve İZBAN sefer saatleri yollarının düzeltilmesi; `Tramvay.GetSeferList` kullanımdan kaldırıldı ([#6](https://github.com/AtaCanYmc/izmir-open-data-go/pull/6)).
- CI biçimlendirme (gofmt) hatasının giderilmesi ([#2](https://github.com/AtaCanYmc/izmir-open-data-go/pull/2)).
- Tramvay sefer sıklığında ondalıklı `Aralik` değerlerinin çözümlenmesi ([#7](https://github.com/AtaCanYmc/izmir-open-data-go/pull/7)).
- `Izban.GetTarife` son parametresinin API'nin beklediği `true`/`false` biçiminde gönderilmesi ([#9](https://github.com/AtaCanYmc/izmir-open-data-go/pull/9)).
- `Eshot.GetYakinDurakList` için koordinat sırasının, `inCoordSys`/`outCoordSys` parametrelerinin ve dizi yanıt tipinin düzeltilmesi ([#10](https://github.com/AtaCanYmc/izmir-open-data-go/pull/10)).
- İstemcide ortak istek katmanı, `APIError` içinde hata gövdesi ve `Retry-After` bilgisi, yanıt boyutu sınırı ([#11](https://github.com/AtaCanYmc/izmir-open-data-go/pull/11)).
- Yol parçalarının kaçışlanması ve doğrulanması (`..`, şema ve sorgu enjeksiyonuna karşı) ([#12](https://github.com/AtaCanYmc/izmir-open-data-go/pull/12)).
- CI'da `-race`, `staticcheck`, `govulncheck`, en düşük ve güncel Go sürümleriyle test, sabitlenmiş Actions sürümleri ([#13](https://github.com/AtaCanYmc/izmir-open-data-go/pull/13)).
- CKAN katalog ve datastore uç noktası, `iter.Seq2` tabanlı sayfalama ve datastore dökümü ([#14](https://github.com/AtaCanYmc/izmir-open-data-go/pull/14)).
- CBS listelerinin tüm kayıtları tek yanıtta döndürdüğünün belgelenmesi ([#15](https://github.com/AtaCanYmc/izmir-open-data-go/pull/15)).
- İZUM, İtfaiye, Turuncu Çember ve Tuvaletler modüllerinin eklenmesi ([#16](https://github.com/AtaCanYmc/izmir-open-data-go/pull/16)).
- İsteğe bağlı yeniden deneme (`WithRetry`), 408, 429 ve 5xx yanıtlarında üstel geri çekilme, `Retry-After` ve `context` iptali desteği ([#17](https://github.com/AtaCanYmc/izmir-open-data-go/pull/17)).
- Yeni Açık Veri API'si (`acikveriwapi.izmir.bel.tr`) desteği ve İZSU baraj durumunun bu servise taşınması, eksik İZSU metotlarının eklenmesi ([#18](https://github.com/AtaCanYmc/izmir-open-data-go/pull/18), [#19](https://github.com/AtaCanYmc/izmir-open-data-go/pull/19)).
- Eksik ESHOT, Metro ve İklim metotlarının eklenmesi, `interface{}` döndüren metotların tiplenmesi ([#20](https://github.com/AtaCanYmc/izmir-open-data-go/pull/20)).
- CSV dosyalarının akış halinde okunması, düzensiz satırların ve BOM'un işlenmesi, sayı dönüştürme hatalarının bildirilmesi ([#21](https://github.com/AtaCanYmc/izmir-open-data-go/pull/21)).
- README, endpoint kataloğu, entegrasyon rehberi ve kullanım örneklerinin güncellenmesi ([#22](https://github.com/AtaCanYmc/izmir-open-data-go/pull/22)).

## Öncelik 1: Güvenilirlik ve kapsam

- JS ve Python SDK'larıyla ortak `specs/api-contract.v1.json` sözleşme testleri.

## Komut satırı aracı ve MCP sunucusu

Ana SDK modülü standart kütüphane ile sınırlı kalır. CLI ve MCP, kendi `go.mod` dosyası olan ayrı bir `cmd/` modülünde yer alır; ek bağımlılıklar (Cobra, resmi MCP Go SDK) yalnızca bu modülde kullanılır.

- `izmir` CLI: `get`, `search`, `inspect`, `datastore`, `stats`, `health`, `completion` komutları; `table`, `json`, `ndjson`, `csv` çıktı biçimleri.
- `izmir-mcp` sunucusu: varsayılan olarak STDIO, isteğe bağlı Streamable HTTP; salt okunur araçlar ve yanıt boyutu sınırları.
- GoReleaser ile Linux, macOS ve Windows ikili dosyaları; Homebrew formülü.

## Öncelik 2 ve sonrası

- Belgelerin JS ve Python SDK'larıyla aynı yapıya getirilmesi (`docs/CLIENT.md`, `docs/CLI.md`, `docs/MCP.md`, `README.en.md`, paket `doc.go` dosyaları).
- Bulanık (fuzz) testler, performans ölçümleri ve gece çalışan canlı API testleri.
- Önbellek, GeoJSON dışa aktarımı gibi ek özellikler yalnızca kullanıcı talebi olursa ele alınır.
