[Ana README](../README.md)

# v0.3.0 Geçiş Notları

`v0.3.0` sürümü `v0.2.x` ile geriye dönük uyumludur. Mevcut genel API imzalarında kırıcı bir değişiklik yapılmamıştır (`apidiff` ile doğrulanır).

## Öne Çıkan Yenilikler

- **Yeni uç noktalar**:
  - `Plaj.GetMaviBayrakliPlajlarList`
  - `Eshot.GetHatHareketSaatleri` ve `Eshot.GetBaglantiTipleri` (JSON + CSV)
  - `Izsu.GetTarifeListesi`, `Izsu.GetAboneSayilari`, `Izsu.GetSuKayiplari`
  - `Vapur.GetDetayListTyped` (`VapurDetay` tipli CSV modeli; `GetDetayList` korunmuştur)
- **İstemci ve çekirdek yardımcılar (sıfır harici bağımlılık)**:
  - `client.WithLogger(*slog.Logger)` ile yapılandırılmış istek günlüğü
  - `client.NewETagTransport` ile `ETag` / `If-None-Match` (`304 Not Modified`) HTTP önbellekleme
  - `client.GetOpenDataBytes` ham Açık Veri yanıt erişimi
  - `core.NewGeoJSONPointFeature` ve `core.NewGeoJSONFeatureCollection` (RFC 7946 `[boylam, enlem]`)
- **Bağımsız `cmd/` modülü**:
  - `izmir` CLI (`get`, `search`, `browse`, `inspect`, `datastore`, `stats`, `health`, `completion`; `table`, `json`, `ndjson`, `csv`, `markdown`, `geojson`; `--where`, `--select`)
  - `izmir-mcp` salt okunur MCP sunucusu (STDIO ve Streamable HTTP, alan-odaklı araçlar ve MCP Resources)
  - GitHub Packages (GHCR) konteyner imajı. GoReleaser ve Homebrew yapılandırması hazırdır, ancak ikili dosyalar henüz yayımlanmadı
