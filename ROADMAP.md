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
- İskele bazlı vapur seferlerinin günlük plan, varış iskeleleri ve `null` olabilen iptal bilgileriyle çözümlenmesi ([#23](https://github.com/AtaCanYmc/izmir-open-data-go/pull/23)).
- Etkinlik detaylarının merkez ve seans modelleriyle çözümlenmesi, boş detay yanıtlarının korunması ([#24](https://github.com/AtaCanYmc/izmir-open-data-go/pull/24)).
- v0.1.0 ile API uyumluluk karşılaştırması ve [v0.2.0 geçiş notları](docs/migration-v0.2.0.md).
- Changelog'daki yinelenen kayıtların temizlenmesi, `client.Client` karşılaştırılabilirliği değişikliğinin sürüm notlarına eklenmesi ve yayın kontrollerinin doğrulanması ([#3](https://github.com/AtaCanYmc/izmir-open-data-go/pull/3)). [v0.2.0 yayımlandı](https://github.com/AtaCanYmc/izmir-open-data-go/releases/tag/v0.2.0).
- JSON yanıt boyutu sınırının ayrıştırılan değerden sonraki veriler de dahil olmak üzere tüm JSON veri kaynaklarında uygulanması ([#26](https://github.com/AtaCanYmc/izmir-open-data-go/pull/26)).
- Yeniden deneme hatalarında son istek hatasıyla birlikte `context.Canceled` ve `context.DeadlineExceeded` bilgilerinin korunması, iptal ve deneme hakkının tükenmesi için regresyon testleri.
- CKAN yineleyicisinde boş sonuç, eksik toplam kayıt sayısı, hatalı sayfalama parametreleri ve `context` iptalinin ele alınması. Sayfalama sırasında sıralama ve tüm tablo dökümünün bellek kullanımı için belge ve test eklenmesi ([#28](https://github.com/AtaCanYmc/izmir-open-data-go/pull/28)).
- Yavaş yanıtlar ve devam eden CSV akışının bağlamla iptal edilmesi için regresyon testleri.
- JS ve Python SDK'larıyla ortak `specs/api-contract.v1.json` sözleşme testleri.
- Doğrulanmış ESHOT veri kapsamının tamamlanması (`GetHatHareketSaatleri`, `GetBaglantiTipleri`). Bağlantı tipleri kaynağının JSON ve CSV yanıtlarının desteklenmesi.
- İZSU tarife listesi, abone sayıları ve su kayıpları metotlarının eklenmesi (`GetTarifeListesi`, `GetAboneSayilari`, `GetSuKayiplari`).
- Mavi bayraklı plajların eklenmesi (`Plaj.GetMaviBayrakliPlajlarList`).
- Bağımsız `cmd/` modülünde `izmir` CLI (`get`, `search`, `inspect`, `datastore`, `stats`, `health`, `completion`; `table`, `json`, `ndjson`, `csv`), `izmir-mcp` sunucusu (STDIO ve Streamable HTTP, salt okunur araçlar, yanıt boyutu sınırı) ve GoReleaser + Homebrew yapılandırması.
- Belgelerin ve yönetişim dosyalarının yenilenmesi (`README.md`, `README.en.md`, `cmd/README.md`, `docs/CLI.md`, `docs/MCP.md`, paket `doc.go` dosyaları, GitHub Issue/PR şablonları, `.editorconfig`, `.gitattributes`).
- API uyumluluk kontrolü (`apidiff.yml`), zamanlanmış canlı API testleri (`live-tests.yml`), CI kapsam çıktısı ve `cmd/` doğrulaması, `well-document-gate.yml` iş akışının commit SHA'sına sabitlenmesi.
- Hedefli fuzz testleri (`FuzzParseRetryAfter`, `FuzzStreamCSV`) ve tekrarlanabilir CSV/CKAN performans ölçümleri (`BenchmarkStreamCSV`, `BenchmarkGetCSV`, `BenchmarkAllDatastoreRecords`).

## Öncelik 1: Veri modeli ve tip güvenliği

- Eczane, İZSU tesis ve CKAN katalog modellerinde doğrulanmış eksik alanların eklenmesi.
- Tramvay planlanan sefer ve Vapur detay CSV modellerinin tiplenmesi.
- `specs/api-contract.v1.json` sözleşme testlerinin tüm 35 servis grubunu kapsayacak şekilde genişletilmesi.
- `v0.3.0` sürümü öncesinde `apidiff` ile geriye dönük uyumluluk doğrulaması ve geçiş notları.

## Öncelik 2: İstemci ergonomisi ve gözlemlenebilirlik

- İsteğe bağlı `log/slog` yapılandırılmış istek/hata günlüğü (`WithLogger`) — yalnızca standart kütüphane.
- HTTP yanıt önbellekleme için `ETag` / `If-None-Match` destekli isteğe bağlı `http.RoundTripper` sarmalayıcısı.
- CBS ve ulaşım noktaları için standart `GeoJSON` (`FeatureCollection`) dönüştürücü yardımcıları.
- Yüksek hacimli CKAN ve CSV akışlarında eşzamanlı sayfa/satır işleme örnekleri ve bellek profili ölçümleri.

## Öncelik 3: CLI, MCP ve ekosistem

- `izmir` CLI için etkileşimli veri seti gezgini (`izmir browse`) ve alan bazlı filtreleme (`--where`, `--select`).
- `izmir` CLI çıktılarına `geojson` ve `markdown` biçimlerinin eklenmesi.
- `izmir-mcp` sunucusuna alan-odaklı yüksek seviyeli araçların eklenmesi (nöbetçi eczane, yaklaşan otobüs, baraj doluluk, otopark durumu) ve kaynak (MCP Resources) desteği.
- GoReleaser yayın iş akışının etiket tabanlı otomatikleştirilmesi ve Homebrew tap doğrulaması.
- `docs/CLIENT.md` ile Go, JS ve Python SDK belgelerinin tam yapısal eşitliğe getirilmesi.
