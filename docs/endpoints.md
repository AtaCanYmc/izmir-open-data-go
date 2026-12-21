# İzmir Open Data Tüm Endpointler (API Uç Noktaları)

Bu belge `izmir-open-data-go` kütüphanesinin desteklediği tüm servisleri ve fonksiyonlarını içerir. Tüm fonksiyonlar ilk parametre olarak `ctx context.Context` alır.

## Afetler

Kullanım: `izmirClient.Afetler.<MethodName>(ctx)`

- `GetAcilDurumToplanmaAlanlari`

## Bisim

Kullanım: `izmirClient.Bisim.<MethodName>(ctx)`

- `GetIstasyonList`

## CKAN

Kullanım: `izmirClient.CKAN.<MethodName>(ctx, ...)`

`acikveri.bizizmir.com` CKAN API'sinin katalog ve datastore metotları.

- `ListPackages`
- `SearchPackages`
- `GetPackage`
- `ListOrganizations`
- `ListGroups`
- `ListTags`
- `SearchDatastore`
- `DumpDatastore`

Kayıtları bir struct tipine çözmek için paket fonksiyonlarını kullanın:

- `endpoints.SearchDatastore[T](ctx, izmirClient.Client, resourceID, opts)`: tek sayfa.
- `endpoints.AllDatastoreRecords[T](ctx, izmirClient.Client, resourceID, opts)`: tüm sayfaları dolaşan `iter.Seq2[T, error]`.

CKAN tabanlı modüller (`Izum`, `Itfaiye`, `Tuvalet`) tek sayfa döndürür ve `CKANDatastoreSearchOptions` alır. Kaynak kimlikleri `endpoints.IzumHizVeSureResource` gibi sabitlerdir; tüm kayıtları dolaşmak veya tabloyu `DumpDatastore` ile indirmek için bunları kullanın.

```go
for kayit, err := range endpoints.AllDatastoreRecords[Tuvalet](ctx, iz.Client, resourceID, endpoints.CKANDatastoreSearchOptions{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(kayit.Adi)
}
```

## Cografi

Kullanım: `izmirClient.Cografi.<MethodName>(ctx)`

- `GetAdaYarimadaList`
- `GetBurunlarList`
- `GetDagTepeList`
- `GetGollerList`
- `GetKorfezKoylarList`
- `GetNehirCaylarList`
- `GetOrmanlarList`
- `GetMeydanlarList`

## Eczaneler

Kullanım: `izmirClient.Eczaneler.<MethodName>(ctx)`

- `GetNobetciList`
- `GetList`

## Egitim

Kullanım: `izmirClient.Egitim.<MethodName>(ctx)`

- `GetEngelliOkullariList`
- `GetAnaokullarList`
- `GetEtutMerkezleriList`
- `GetHalkEgitimList`
- `GetIlkokullarList`
- `GetKolejlerList`
- `GetLiselerList`
- `GetMeslekLiseleriList`
- `GetOrtaokullarList`
- `GetSanatOkullariList`
- `GetUniversitelerList`
- `GetMilliEgitimList`

## Eshot

Kullanım: `izmirClient.Eshot.<MethodName>(ctx)`

- `GetHatlar`
- `GetHareketSaatleri`
- `AllHareketSaatleri` (akış)
- `GetDuraklar`
- `GetHatGuzergahlari`
- `AllHatGuzergahlari` (akış)
- `GetBaglantiHatlari`
- `GetDuragaYaklasanOtobusList`
- `GetHattinYaklasanOtobusleri`
- `GetHatOtobusKonumlari`
- `GetYakinDurakList`

## Etkinlikler

Kullanım: `izmirClient.Etkinlikler.<MethodName>(ctx)`

- `GetList`
- `GetEtkinlikById`

## Hizmet

Kullanım: `izmirClient.Hizmet.<MethodName>(ctx)`

- `GetHizmetNoktaList`

## Iklim

Kullanım: `izmirClient.Iklim.<MethodName>(ctx)`

- `GetGununHavaKalitesi`
- `GetGunlukHavaKalitesiOlcumleri`
- `GetHavaKalitesiIstasyonlari`

## Itfaiye

Kullanım: `izmirClient.Itfaiye.<MethodName>(ctx, ...)`

- `GetGruplar`
- `GetAcilMudahaleIstatistigi`
- `GetEgitimHizmetleri`

## Izban

Kullanım: `izmirClient.Izban.<MethodName>(ctx)`

- `GetTarife`
- `GetIstasyonList`
- `GetHareketSaatleri`
- `GetDurakMesafeleri`

## IzmirimKart

Kullanım: `izmirClient.IzmirimKart.<MethodName>(ctx)`

- `GetDolumNoktalari`

## Izsu

Kullanım: `izmirClient.Izsu.<MethodName>(ctx)`

- `GetSuUretimiDagilimi`
- `GetSuUretimiDagilimiByYil`
- `GetGunlukSuUretimi`
- `GetCevreIlceSuAnalizi`
- `GetSubeList`
- `GetVezneList`
- `GetBarajTesisleri`
- `GetBarajSuDurumu`
- `GetSuKaliteRaporu`
- `GetSuKaliteRaporuGruplu`
- `GetAskidaFaturaListesi`
- `GetBarajDolulukOranlari` (kullanımdan kaldırıldı: servis 410 döndürüyor; yerine `GetBarajSuDurumu`)

Baraj tesisleri, baraj su durumu, su kalitesi ve askıda fatura metotları yeni Açık Veri API'sini (`acikveriwapi.izmir.bel.tr`) kullanır. Su kalitesi metotları `GetBarajTesisleri` yanıtındaki tesis kimliğini (UUID) alır.

## Iztek

Kullanım: `izmirClient.Iztek.<MethodName>(ctx)`

- `GetAskidaIzmirimKartIstatistik`

## Izum

Kullanım: `izmirClient.Izum.<MethodName>(ctx, opts)`

İZUM otoparkları için `Otopark.GetList`, trafik kameraları için `Trafik.GetKameraList` kullanın.

- `GetAnaArterHizVeSure`
- `GetVmsPanolari`
- `GetAracSayimVerileri`

## Kamu

Kullanım: `izmirClient.Kamu.<MethodName>(ctx)`

- `GetBankalarList`
- `GetBelediyelerList`
- `GetBolgeMudurlukleriList`
- `GetDefterdarliklarList`
- `GetDerneklerList`
- `GetEvlendirmeDaireleriList`
- `GetIlIlceMudurlukleriList`
- `GetItfaiyeGruplariList`
- `GetKonsolosluklarList`
- `GetMeslekOdalariList`
- `GetNoterlerList`
- `GetNufusMudurlukleriList`
- `GetPttList`
- `GetTurizmDanismaList`
- `GetVergiDaireleriList`
- `GetMaskematikNoktalariList`

## Kutuphane

Kullanım: `izmirClient.Kutuphane.<MethodName>(ctx)`

- `GetKutuphanelerList`
- `GetKulturMerkezleriList`
- `GetOperaVeBaleList`
- `GetGaleriVeSalonlarList`
- `GetSenfoniOrkestrasiList`
- `GetSinemalarList`
- `GetTiyatrolarList`
- `GetMuzelerList`

## Metro

Kullanım: `izmirClient.Metro.<MethodName>(ctx)`

- `GetIstasyonList`
- `GetSeferSaatleri`
- `GetDurakMesafeleri`

## Muhtarliklar

Kullanım: `izmirClient.Muhtarliklar.<MethodName>(ctx)`

- `GetList`

## Otopark

Kullanım: `izmirClient.Otopark.<MethodName>(ctx)`

- `GetList`
- `GetUcretler`

## Pazarlar

Kullanım: `izmirClient.Pazarlar.<MethodName>(ctx)`

- `GetList`
- `GetBalikHalFiyatlari`
- `GetSebzeMeyveHalFiyatlari`

## Plaj

Kullanım: `izmirClient.Plaj.<MethodName>(ctx)`

- `GetPlajlarList`
- `GetHamamlarList`
- `GetKaplicalarList`
- `GetFuarList`

## Saglik

Kullanım: `izmirClient.Saglik.<MethodName>(ctx)`

- `GetAcilYardimIstasyonlariList`
- `GetAileSagligiMerkezleriList`
- `GetAgizDisSagligiMerkezleriList`
- `GetAnaCocukSagligiMerkezleriList`
- `GetDalMerkezleriList`
- `GetHastanelerList`
- `GetKanMerkezleriList`
- `GetLaboratuvarlarList`
- `GetPolikliniklerList`
- `GetTipMerkezleriList`
- `GetToplumSagligiMerkezleriList`
- `GetVeremSavasDispanserleriList`
- `GetVeterinerliklerList`

## Sosyal

Kullanım: `izmirClient.Sosyal.<MethodName>(ctx)`

- `GetAileDayanismaMerkezleriList`
- `GetCocukGenclikMerkezleriList`
- `GetCocukYuvalariList`
- `GetHuzurevleriList`
- `GetToplumMerkezleriList`
- `GetYetistirmeYurtlariList`

## Spor

Kullanım: `izmirClient.Spor.<MethodName>(ctx)`

- `GetHipodromList`
- `GetSporSalonlariList`
- `GetStadyumlarList`
- `GetYuruyusYollari`

## Taksi

Kullanım: `izmirClient.Taksi.<MethodName>(ctx)`

- `GetDurakList`

## Tarihi

Kullanım: `izmirClient.Tarihi.<MethodName>(ctx)`

- `GetAntikKentlerList`
- `GetAntikKentYapilariList`
- `GetKoskVeKonaklarList`
- `GetKuleAnitHeykellerList`
- `GetTarihiCarsiHanlarList`
- `GetTarihiSuYapilariList`
- `GetTarihiYapilarList`

## Trafik

Kullanım: `izmirClient.Trafik.<MethodName>(ctx)`

- `GetKameraList`

## Tramvay

Kullanım: `izmirClient.Tramvay.<MethodName>(ctx)`

- `GetHatList`
- `GetSeferList`
- `GetIstasyonList`
- `GetSeferSiklikList`
- `GetPlanlananiSeferSayilari`
- `GetDurakMesafeleri`

## Tren

Kullanım: `izmirClient.Tren.<MethodName>(ctx)`

- `GetTrenGarlariList`
- `GetHavaalaniList`
- `GetOtobusTerminalleriList`
- `GetAracMuayeneIstasyonlariList`

## TuruncuCember

Kullanım: `izmirClient.TuruncuCember.<MethodName>(ctx)`

- `GetIsletmeler`
- `GetIsletme`
- `GetSayilar`

## Tuvalet

Kullanım: `izmirClient.Tuvalet.<MethodName>(ctx, opts)`

- `GetAkilliTuvaletler`
- `GetModulerTuvaletler`

## Vapur

Kullanım: `izmirClient.Vapur.<MethodName>(ctx)`

- `GetHareketSaatleri`
- `GetCalismaGunleri`
- `GetHareketSaatleriByHat`
- `GetIskeleList`
- `GetDetayList`

## Wizmirnet

Kullanım: `izmirClient.Wizmirnet.<MethodName>(ctx)`

- `GetList`

