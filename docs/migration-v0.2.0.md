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
