# v0.2.0 Geçiş Notları

## Vapur iskele seferleri

`Vapur.GetHareketSaatleriByHat` metodunun dönüş tipi v0.2.0'da
`[]endpoints.VapurHatti` yerine `*endpoints.GunlukVapurPlani` olmuştur.
Servis, iskele ve gün kimlikleriyle birlikte seferlerin yer aldığı bir JSON
nesnesi döndürür.

Seferleri doğrudan yanıtın `Seferler` alanından okuyun. Örneğin, 1 numaralı
iskele için pazartesi günü hareket saatlerini ve varış iskelelerini listeleyin:

```go
plan, err := api.Vapur.GetHareketSaatleriByHat(ctx, "1", 1)
if err != nil {
	return err
}
for _, sefer := range plan.Seferler {
	for _, varis := range sefer.VarisYerleri {
		fmt.Printf("%s - %s\n", sefer.KalkisSaati, varis.IskeleAdi)
	}
}
```

`GunID` ve `IskeleID` alanları ilgili gün ve iskelenin kimliklerini taşır.
`IptalMi` ve `IptalAciklama` işaretçi tipleridir. Servis bu alanları
`null` gönderdiğinde değerleri `nil` olur.

İki iskele arasındaki sefer saatlerini veren `Vapur.GetHareketSaatleri`
metodu `[]endpoints.VapurHatti` döndürmeye devam eder.

## Etkinlik detayları

`Etkinlikler.GetEtkinlikById` metodunun dönüş tipi
`*endpoints.IzmirEtkinlik` tipinden `*endpoints.IzmirEtkinlikDetay` tipine
değişmiştir. `EtkinlikMerkezi`, merkez adı, adres, iletişim ve koordinat
bilgilerini içeren `*endpoints.EtkinlikMerkeziDetay` nesnesidir.
`SeansListesi` başlangıç ve bitiş tarihlerini, doluluk oranını, seansın
ücretsiz olup olmadığını ve bilet satış bilgilerini içerir.

Detay servisi etkinliğin kimliğini döndürmez. Sorguda kullanılan kimliği
veya `GetList` yanıtındaki `Id` değerini kullanın. Önceden üst düzey
alanlar olarak erişilen tarih ve bilet bilgilerini detay yanıtında
ilgili seans üzerinden okuyun.

```go
detay, err := api.Etkinlikler.GetEtkinlikById(ctx, 6835)
if err != nil {
	return err
}
if detay != nil && detay.Adi != nil {
	fmt.Println(*detay.Adi)
	if detay.EtkinlikMerkezi != nil {
		fmt.Println(detay.EtkinlikMerkezi.Adi)
	}
	for _, seans := range detay.SeansListesi {
		fmt.Printf("%s - %s\n", seans.SeansBaslangicTarihi, seans.SeansBitisTarihi)
	}
}
```

Detay yanıtının metin alanları işaretçidir. Servis bazı kimlikler için
HTTP 200 ile tüm alanları `null` gönderebilir. Bu durumda `Adi`,
`EtkinlikMerkezi` ve `SeansListesi` değerleri `nil` olur.
`SeansListesi` içindeki `BiletSatisLinki` alanı da `nil` olabilir.
`GetList` metodunun dönüş tipi `[]endpoints.IzmirEtkinlik` olarak kalır.
