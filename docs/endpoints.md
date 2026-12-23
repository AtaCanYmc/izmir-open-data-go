# İzmir Open Data Tüm Endpointler (API Uç Noktaları)

Bu belge `izmir-open-data-go` kütüphanesinin desteklediği tüm servisleri ve fonksiyonlarını içerir. Tüm metotlar ilk parametre olarak `ctx context.Context` alır. Aşağıda her metodun parametreleri gösterilmiştir.

## Afetler

İstemci alanı: `izmirClient.Afetler`

- `GetAcilDurumToplanmaAlanlari(ctx)`

## Bisim

İstemci alanı: `izmirClient.Bisim`

- `GetIstasyonList(ctx)`

## CKAN

İstemci alanı: `izmirClient.CKAN`

`acikveri.bizizmir.com` CKAN API'sinin katalog ve datastore metotları.

- `ListPackages(ctx, limit, offset int)`
- `SearchPackages(ctx, opts CKANPackageSearchOptions)`
- `GetPackage(ctx, idOrName string)`
- `ListOrganizations(ctx)`
- `ListGroups(ctx)`
- `ListTags(ctx, query string)`
- `SearchDatastore(ctx, resourceID string, opts CKANDatastoreSearchOptions)`
- `DumpDatastore(ctx, resourceID string)`

Kayıtları bir struct tipine çözmek için paket fonksiyonlarını kullanın:

- `endpoints.SearchDatastore[T](ctx, izmirClient.Client, resourceID, opts)`: tek sayfa.
- `endpoints.AllDatastoreRecords[T](ctx, izmirClient.Client, resourceID, opts)`: tüm sayfaları dolaşan `iter.Seq2[T, error]`.

CKAN tabanlı İZUM, itfaiye istatistikleri ve tuvalet metotları `CKANDatastoreSearchOptions` ile tek sayfa döndürür. `Otopark.GetUcretler` de CKAN kullanır ve sayfalama için `limit` ile `offset` alır. Sonuçta kayıtlar `Records`, toplam kayıt sayısı `Total` alanındadır. Kaynak kimlikleri `endpoints.IzumHizVeSureResource` gibi sabitlerdir; tüm kayıtları dolaşmak veya tabloyu `DumpDatastore` ile indirmek için bunları kullanın.

Sayfalama parametreleri negatif olamaz. `AllDatastoreRecords` varsayılan olarak 100 kayıtlık sayfaları `_id asc` sırasıyla getirir. Özel bir `Sort` belirtildiğinde, eşit değerli kayıtların sırasını belirlemek için sonuna `_id asc` eklenir. Bu sıralama değişmeyen tablolar için geçerlidir; tablo güncellenirken sonuçlar değişebilir. Yineleyici bağlam iptal edildiğinde yeni kayıt vermeyi durdurur ve bağlam hatasını bir kez döndürür. Eksik toplam, geçersiz sayfalama bilgisi veya bildirilen toplamdan önce boş sayfa hata oluşturur.

Büyük tablolar için sayfalı yineleyiciyi tercih edin. `DumpDatastore` tüm tabloyu tek istekte belleğe alır. Ayrıntılar için [CKAN sayfalama ve bellek kullanımı](integration.md#ckan-sayfalama-ve-bellek-kullanımı) bölümüne bakın.

```go
for kayit, err := range endpoints.AllDatastoreRecords[endpoints.AkilliTuvalet](ctx, izmirClient.Client, endpoints.TuvaletAkilliResource, endpoints.CKANDatastoreSearchOptions{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(kayit.TesisAdi)
}
```

## Cografi

İstemci alanı: `izmirClient.Cografi`

- `GetAdaYarimadaList(ctx)`
- `GetBurunlarList(ctx)`
- `GetDagTepeList(ctx)`
- `GetGollerList(ctx)`
- `GetKorfezKoylarList(ctx)`
- `GetNehirCaylarList(ctx)`
- `GetOrmanlarList(ctx)`
- `GetMeydanlarList(ctx)`

## Eczaneler

İstemci alanı: `izmirClient.Eczaneler`

- `GetNobetciList(ctx)`
- `GetList(ctx)`

## Egitim

İstemci alanı: `izmirClient.Egitim`

- `GetEngelliOkullariList(ctx)`
- `GetAnaokullarList(ctx)`
- `GetEtutMerkezleriList(ctx)`
- `GetHalkEgitimList(ctx)`
- `GetIlkokullarList(ctx)`
- `GetKolejlerList(ctx)`
- `GetLiselerList(ctx)`
- `GetMeslekLiseleriList(ctx)`
- `GetOrtaokullarList(ctx)`
- `GetSanatOkullariList(ctx)`
- `GetUniversitelerList(ctx)`
- `GetMilliEgitimList(ctx)`

## Eshot

İstemci alanı: `izmirClient.Eshot`

- `GetHatlar(ctx)`
- `GetHareketSaatleri(ctx)`
- `AllHareketSaatleri(ctx)` (akış)
- `GetDuraklar(ctx)`
- `GetHatGuzergahlari(ctx)`
- `AllHatGuzergahlari(ctx)` (akış)
- `GetBaglantiHatlari(ctx)`
- `GetHatHareketSaatleri(ctx, hatNo, yon int, tarih time.Time)`
- `GetBaglantiTipleri(ctx)`
- `GetDuragaYaklasanOtobusList(ctx, durakId int)`
- `GetHattinYaklasanOtobusleri(ctx, hatId, durakId int)`
- `GetHatOtobusKonumlari(ctx, hatId int)`
- `GetYakinDurakList(ctx, enlem, boylam float64)`

`AllHareketSaatleri` ve `AllHatGuzergahlari`, tipli kayıtları `iter.Seq2[T, error]` ile tek tek verir. Ayrıntılar için [akışla CSV okuma](integration.md#büyük-csv-dosyalarını-akışla-okuma) bölümüne bakın.

## Etkinlikler

İstemci alanı: `izmirClient.Etkinlikler`

- `GetList(ctx)`
- `GetEtkinlikById(ctx, etkinlikId int)` → `*IzmirEtkinlikDetay`

`GetList`, etkinlikleri `IzmirEtkinlik` olarak listeler. Detay yanıtı,
etkinlik merkezinin adres ve iletişim bilgilerini, açıklamaları ve
`SeansListesi` alanındaki seans ve bilet bilgilerini içerir. Dönüş tipi
v0.2.0'da değişmiştir. Servis bazı kimlikler için tüm detay alanlarını
`null` olarak döndürebilir. Ayrıntılar için
[geçiş notlarına](migration-v0.2.0.md#etkinlik-detayları) bakın.

## Hizmet

İstemci alanı: `izmirClient.Hizmet`

- `GetHizmetNoktaList(ctx)`

## Iklim

İstemci alanı: `izmirClient.Iklim`

- `GetGununHavaKalitesi(ctx)`
- `GetGunlukHavaKalitesiOlcumleri(ctx, tarih string)`
- `GetHavaKalitesiIstasyonlari(ctx)`

## Itfaiye

İstemci alanı: `izmirClient.Itfaiye`

- `GetGruplar(ctx)`
- `GetAcilMudahaleIstatistigi(ctx, opts CKANDatastoreSearchOptions)`
- `GetEgitimHizmetleri(ctx, opts CKANDatastoreSearchOptions)`

## Izban

İstemci alanı: `izmirClient.Izban`

- `GetTarife(ctx, binisIstasyonuId, inisIstasyonuId, aktarma, httMi int)`
- `GetIstasyonList(ctx)`
- `GetHareketSaatleri(ctx, kalkisIstasyonId, varisIstasyonId int)`
- `GetDurakMesafeleri(ctx)`

## IzmirimKart

İstemci alanı: `izmirClient.IzmirimKart`

- `GetDolumNoktalari(ctx)`

## Izsu

İstemci alanı: `izmirClient.Izsu`

- `GetSuUretimiDagilimi(ctx)`
- `GetSuUretimiDagilimiByYil(ctx, yil int)`
- `GetGunlukSuUretimi(ctx)`
- `GetCevreIlceSuAnalizi(ctx)`
- `GetSubeList(ctx)`
- `GetVezneList(ctx)`
- `GetBarajTesisleri(ctx)`
- `GetBarajSuDurumu(ctx, opts IzsuBarajSuDurumuOptions)`
- `GetSuKaliteRaporu(ctx, facilityID string, analysisDate time.Time)`
- `GetSuKaliteRaporuGruplu(ctx, facilityID string, analysisDate time.Time)`
- `GetAskidaFaturaListesi(ctx, opts IzsuODataOptions)`
- `GetTarifeListesi(ctx)`
- `GetAboneSayilari(ctx, yil, ay int)`
- `GetSuKayiplari(ctx)`
- `GetBarajDolulukOranlari(ctx)` (kullanımdan kaldırıldı: servis 410 döndürüyor; yerine `GetBarajSuDurumu`)

Baraj tesisleri, baraj su durumu, su kalitesi ve askıda fatura metotları yeni Açık Veri API'sini (`acikveriwapi.izmir.bel.tr`) kullanır.

- `GetBarajSuDurumu`: boş seçeneklerle son günün, `Tarih` ile belirli bir günün, `Yil` ile belirtilen yılın verisini döndürür. `Tarih` ve `Yil` aynı anda verilemez.
- `GetBarajTesisleri`: `IzsuTesis.Lang` alanının türü `*int`'tir. `v0.3.0` sürümünde `*string` olduğu için bu metot her canlı yanıtta çözümleme hatası veriyordu; alanı kullanan kodu yeni türe göre güncelleyin.
- Su kalitesi metotları `GetBarajTesisleri` yanıtındaki `Data` dizisinden tesis kimliğini (UUID) alır. `time.Time{}` son analiz tarihini seçer. Gruplu rapor ölçü birimlerini ve standartları da içerir.
- `GetAskidaFaturaListesi`: OData sayfalaması kullanır. `Limit` varsayılan olarak 100, en fazla 10.000 kayıttır. `Offset`, `Filter` ve `OrderBy` ile seçim yapılabilir. Kayıtlar `Value`, toplam kayıt sayısı `Count` alanındadır.

## Iztek

İstemci alanı: `izmirClient.Iztek`

- `GetAskidaIzmirimKartIstatistik(ctx)`

## Izum

İstemci alanı: `izmirClient.Izum`

İZUM otoparkları için `Otopark.GetList`, trafik kameraları için `Trafik.GetKameraList` kullanın.

- `GetAnaArterHizVeSure(ctx, opts CKANDatastoreSearchOptions)`
- `GetVmsPanolari(ctx, opts CKANDatastoreSearchOptions)`
- `GetAracSayimVerileri(ctx, opts CKANDatastoreSearchOptions)`

## Kamu

İstemci alanı: `izmirClient.Kamu`

- `GetBankalarList(ctx)`
- `GetBelediyelerList(ctx)`
- `GetBolgeMudurlukleriList(ctx)`
- `GetDefterdarliklarList(ctx)`
- `GetDerneklerList(ctx)`
- `GetEvlendirmeDaireleriList(ctx)`
- `GetIlIlceMudurlukleriList(ctx)`
- `GetItfaiyeGruplariList(ctx)`
- `GetKonsolosluklarList(ctx)`
- `GetMeslekOdalariList(ctx)`
- `GetNoterlerList(ctx)`
- `GetNufusMudurlukleriList(ctx)`
- `GetPttList(ctx)`
- `GetTurizmDanismaList(ctx)`
- `GetVergiDaireleriList(ctx)`
- `GetMaskematikNoktalariList(ctx)`

## Kutuphane

İstemci alanı: `izmirClient.Kutuphane`

- `GetKutuphanelerList(ctx)`
- `GetKulturMerkezleriList(ctx)`
- `GetOperaVeBaleList(ctx)`
- `GetGaleriVeSalonlarList(ctx)`
- `GetSenfoniOrkestrasiList(ctx)`
- `GetSinemalarList(ctx)`
- `GetTiyatrolarList(ctx)`
- `GetMuzelerList(ctx)`

## Metro

İstemci alanı: `izmirClient.Metro`

- `GetIstasyonList(ctx)`
- `GetSeferSaatleri(ctx)`
- `GetDurakMesafeleri(ctx)`

## Muhtarliklar

İstemci alanı: `izmirClient.Muhtarliklar`

- `GetList(ctx)`

## Otopark

İstemci alanı: `izmirClient.Otopark`

- `GetList(ctx)`
- `GetUcretler(ctx, limit int, offset int)`

## Pazarlar

İstemci alanı: `izmirClient.Pazarlar`

- `GetList(ctx)`
- `GetBalikHalFiyatlari(ctx, tarih string)`
- `GetSebzeMeyveHalFiyatlari(ctx, tarih string)`

## Plaj

İstemci alanı: `izmirClient.Plaj`

- `GetPlajlarList(ctx)`
- `GetHamamlarList(ctx)`
- `GetKaplicalarList(ctx)`
- `GetFuarList(ctx)`
- `GetMaviBayrakliPlajlarList(ctx)`

## Saglik

İstemci alanı: `izmirClient.Saglik`

- `GetAcilYardimIstasyonlariList(ctx)`
- `GetAileSagligiMerkezleriList(ctx)`
- `GetAgizDisSagligiMerkezleriList(ctx)`
- `GetAnaCocukSagligiMerkezleriList(ctx)`
- `GetDalMerkezleriList(ctx)`
- `GetHastanelerList(ctx)`
- `GetKanMerkezleriList(ctx)`
- `GetLaboratuvarlarList(ctx)`
- `GetPolikliniklerList(ctx)`
- `GetTipMerkezleriList(ctx)`
- `GetToplumSagligiMerkezleriList(ctx)`
- `GetVeremSavasDispanserleriList(ctx)`
- `GetVeterinerliklerList(ctx)`

## Sosyal

İstemci alanı: `izmirClient.Sosyal`

- `GetAileDayanismaMerkezleriList(ctx)`
- `GetCocukGenclikMerkezleriList(ctx)`
- `GetCocukYuvalariList(ctx)`
- `GetHuzurevleriList(ctx)`
- `GetToplumMerkezleriList(ctx)`
- `GetYetistirmeYurtlariList(ctx)`

## Spor

İstemci alanı: `izmirClient.Spor`

- `GetHipodromList(ctx)`
- `GetSporSalonlariList(ctx)`
- `GetStadyumlarList(ctx)`
- `GetYuruyusYollari(ctx)`

## Taksi

İstemci alanı: `izmirClient.Taksi`

- `GetDurakList(ctx)`

## Tarihi

İstemci alanı: `izmirClient.Tarihi`

- `GetAntikKentlerList(ctx)`
- `GetAntikKentYapilariList(ctx)`
- `GetKoskVeKonaklarList(ctx)`
- `GetKuleAnitHeykellerList(ctx)`
- `GetTarihiCarsiHanlarList(ctx)`
- `GetTarihiSuYapilariList(ctx)`
- `GetTarihiYapilarList(ctx)`

## Trafik

İstemci alanı: `izmirClient.Trafik`

- `GetKameraList(ctx)`

## Tramvay

İstemci alanı: `izmirClient.Tramvay`

- `GetHatList(ctx)`
- `GetSeferList(ctx)` (kullanımdan kaldırıldı, yerine `GetSeferSiklikList`)
- `GetIstasyonList(ctx, seferId int)`
- `GetSeferSiklikList(ctx, seferId int)`
- `GetPlanlananiSeferSayilari(ctx)`
- `GetPlanlananSeferSayilariTyped(ctx)`
- `GetDurakMesafeleri(ctx, hat string)` (hat değerleri: `karsiyaka`, `konak-sag`, `konak-sol`, `cigili`)

## Tren

İstemci alanı: `izmirClient.Tren`

- `GetTrenGarlariList(ctx)`
- `GetHavaalaniList(ctx)`
- `GetOtobusTerminalleriList(ctx)`
- `GetAracMuayeneIstasyonlariList(ctx)`

## TuruncuCember

İstemci alanı: `izmirClient.TuruncuCember`

- `GetIsletmeler(ctx)`
- `GetIsletme(ctx, id int)`
- `GetSayilar(ctx)`

## Tuvalet

İstemci alanı: `izmirClient.Tuvalet`

- `GetAkilliTuvaletler(ctx, opts CKANDatastoreSearchOptions)`
- `GetModulerTuvaletler(ctx, opts CKANDatastoreSearchOptions)`

## Vapur

İstemci alanı: `izmirClient.Vapur`

- `GetHareketSaatleri(ctx, kalkis, varis string, gunTipi int, detay int)`
- `GetCalismaGunleri(ctx)`
- `GetHareketSaatleriByHat(ctx, iskeleId string, gunId int)` → `*GunlukVapurPlani`
- `GetIskeleList(ctx)`
- `GetDetayList(ctx)`
- `GetDetayListTyped(ctx)`

`GetHareketSaatleriByHat`, belirtilen iskelenin günlük hareket planını
`GunID`, `IskeleID` ve `Seferler` alanlarıyla döndürür. Her sefer kalkış
saatini, varış iskelelerini ve varsa iptal bilgisini içerir. İptal alanları
(`IptalMi`, `IptalAciklama`) boş olabilir. Dönüş tipi v0.2.0'da değişmiştir.
Ayrıntılar için [geçiş notlarına](migration-v0.2.0.md#vapur-iskele-seferleri) bakın.

## Wizmirnet

İstemci alanı: `izmirClient.Wizmirnet`

- `GetList(ctx)`
