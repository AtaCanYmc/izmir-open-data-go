# v0.2.0 Geçiş Notları

Bu belge v0.1.0'dan v0.2.0'a geçerken gereken kaynak kodu ve davranış
değişikliklerini açıklar. En düşük Go sürümü 1.25.1'dir. v0.2.0
yayımlandıktan sonra modülü şu komutla güncelleyebilirsiniz:

```bash
go get github.com/AtaCanYmc/izmir-open-data-go@v0.2.0
```

## Değişen metot imzaları

Aşağıdaki sekiz metodun ilk dönüş tipi değişmiştir. İkinci dönüş değeri
`error`, parametreler ise aynı kalmıştır. Bu metotları kendi
arayüzlerinizde (`interface`) tanımlıyorsanız dönüş tiplerini de
güncelleyin.

| Metot | v0.1.0 dönüş tipi | v0.2.0 dönüş tipi |
| --- | --- | --- |
| `Eshot.GetYakinDurakList` | `*core.OnemliYerWrapper[core.DefaultOnemliYer]` | `[]endpoints.EshotYakinDurak` |
| `Izban.GetIstasyonList` | `interface{}` | `[]endpoints.IzbanIstasyon` |
| `Izban.GetHareketSaatleri` | `interface{}` | `[]endpoints.IzbanSeferSaati` |
| `Otopark.GetUcretler` | `map[string]interface{}` | `*endpoints.CKANDatastoreSearchResult[endpoints.OtoparkUcreti]` |
| `Vapur.GetCalismaGunleri` | `interface{}` | `[]endpoints.VapurGun` |
| `Vapur.GetHareketSaatleri` | `interface{}` | `[]endpoints.VapurHatti` |
| `Vapur.GetHareketSaatleriByHat` | `[]endpoints.VapurHatti` | `*endpoints.GunlukVapurPlani` |
| `Etkinlikler.GetEtkinlikById` | `*endpoints.IzmirEtkinlik` | `*endpoints.IzmirEtkinlikDetay` |

### ESHOT yakın duraklar

Yanıt artık doğrudan bir durak dilimidir. Eski sarmalayıcıdaki
`Kayitlar` ve `KayitSayisi` alanları yerine dilimi ve uzunluğunu kullanın.
`DurakID` ve `Adi` metin, `Enlem`, `Boylam` ve metre cinsinden
`Mesafe` sayısal alanlardır.

```go
duraklar, err := api.Eshot.GetYakinDurakList(ctx, 38.419, 27.128)
if err != nil {
	return err
}
fmt.Println(len(duraklar))
for _, durak := range duraklar {
	fmt.Println(durak.DurakID, durak.Adi, durak.Mesafe)
}
```

Metot, WGS 84 koordinatlarını enlem ve boylam sırasıyla alır. İstek
parametrelerinin sırası SDK içinde düzeltilmiştir. Geçersiz koordinatlar
istek yapılmadan hata döndürür.

### İZBAN istasyonları ve hareket saatleri

Sonuçlardan doğrudan tipli alanları okuyun. İstasyon koordinatları API'nin
gönderdiği biçimde metin olarak korunur.

```go
istasyonlar, err := api.Izban.GetIstasyonList(ctx)
if err != nil {
	return err
}
for _, istasyon := range istasyonlar {
	fmt.Println(istasyon.IstasyonID, istasyon.IstasyonAdi)
}

seferler, err := api.Izban.GetHareketSaatleri(ctx, 1, 2)
if err != nil {
	return err
}
for _, sefer := range seferler {
	fmt.Println(sefer.HareketSaati, sefer.VarisSaati)
}
```

Hareket saatleri yolu `izban/sefersaatleri/{kalkis}/{varis}` olarak
düzeltilmiştir. `Izban.GetTarife` metodunun `httMi` parametresi
`int` olarak kalır. Sıfır `false`, diğer değerler `true` olarak
gönderilir.

### Otopark ücretleri

CKAN sorgusunun kayıtlarına `Records`, toplam kayıt sayısına `Total`
alanlarından erişin. Ücret alanlarının çoğu `*float64` tipindedir ve
`nil` ücret bilgisinin bulunmadığını gösterir. `Saat0_3` ve
`Saat3_6` kaynak sütunların biçimi nedeniyle metin olarak korunur.

```go
sayfa, err := api.Otopark.GetUcretler(ctx, 20, 0)
if err != nil {
	return err
}
fmt.Println(sayfa.Total)
for _, ucret := range sayfa.Records {
	if ucret.Saat0_2 != nil {
		fmt.Println(ucret.OtoparkAdi, *ucret.Saat0_2)
	}
}
```

`limit` ve `offset` sayfalama parametreleridir. Sıfır limit
portalın varsayılan sayfa boyutunu kullanır. Tüm kayıtlar için
`endpoints.AllDatastoreRecords[endpoints.OtoparkUcreti]` ile
`endpoints.OtoparkUcretResource` kullanılabilir. `Otopark.GetList`
isteğinin yolu da `ibb/izum/otoparklar` olarak düzeltilmiştir.

### Vapur çalışma günleri ve hat saatleri

`GetCalismaGunleri`, `GunID` ve `Gun` alanlarını içeren
`[]endpoints.VapurGun` döndürür. `GetHareketSaatleri` ise iki iskele
arasındaki hat ve güzergah bilgisini `[]endpoints.VapurHatti` olarak
döndürür. Kalkış ve varış saatleri boş olabildiği için işaretçi tipleridir.

```go
gunler, err := api.Vapur.GetCalismaGunleri(ctx)
if err != nil {
	return err
}
for _, gun := range gunler {
	fmt.Println(gun.GunID, gun.Gun)
}

hatlar, err := api.Vapur.GetHareketSaatleri(ctx, "1", "2", 1, 0)
if err != nil {
	return err
}
for _, hat := range hatlar {
	fmt.Println(hat.HatAdi)
	for _, satir := range hat.SeferSatirlari {
		for _, saat := range satir.SeferSaatleri {
			if saat.KalkisSaati != nil {
				fmt.Println(*saat.KalkisSaati)
			}
		}
	}
}
```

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

İki iskele arasındaki sefer saatleri için
`Vapur.GetHareketSaatleri` ve `[]endpoints.VapurHatti` tipini
kullanın.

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

## Model ve istemci uyumluluğu

- `endpoints.TramvaySefer.Aralik` ve
  `endpoints.TramvaySeferSikligi.Aralik` artık `float64` tipindedir.
  Örneğin 7,5 dakikalık sefer aralığı kesirli olarak korunur.
  Süre hesaplarında ve açık tipli atamalarda bu değişikliği dikkate alın.
- `client.Client` artık karşılaştırılabilir bir Go tipi değildir.
  İstemci değerlerini `==` veya `!=` ile karşılaştıran ya da
  `map[client.Client]` anahtarı olarak kullanan kodu güncelleyin.
  İstemci kimliğini izlemek için `*client.Client` işaretçileri
  kullanılabilir.
- `izmir.Izmir`, `client.Client`, `core.APIError` ve
  `core.DefaultOnemliYer` yapılarına yeni alanlar eklenmiştir. Alan
  sırasına göre yazılan struct literal ifadelerini isimli alanlarla
  güncelleyin. İstemciyi ve endpoint gruplarını başlatmak için
  `izmir.New()` ve `client.NewClient()` yapıcılarını kullanın.

## Kullanımdan kaldırılan metotlar

| Eski metot | Yeni kullanım |
| --- | --- |
| `Izsu.GetBarajDolulukOranlari(ctx)` | `Izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})` |
| `Tramvay.GetSeferList(ctx)` | `Tramvay.GetSeferSiklikList(ctx, seferId)` |

Eski İZSU baraj servisi HTTP 410 döndürmektedir. Yeni metodun
`Data` alanı baraj kayıtlarını içerir. Eski `DolulukOrani`,
`SuDurumu` ve `SuYuksekligi` alanlarının karşılıkları sırasıyla
`OccupancyRate`, `WaterStatus` (m³) ve `WaterLevel` (metre)
alanlarıdır. Tesis adı `DamWellFacility.Name` işaretçisinden,
UUID kimliği `DamWellFacility.ID` alanından okunur.

```go
durum, err := api.Izsu.GetBarajSuDurumu(ctx, endpoints.IzsuBarajSuDurumuOptions{})
if err != nil {
	return err
}
for _, baraj := range durum.Data {
	if baraj.DamWellFacility.Name != nil {
		fmt.Printf("%s: %.2f%%\n", *baraj.DamWellFacility.Name, baraj.OccupancyRate)
	}
}
```

Boş seçenekler son günü seçer. Belirli bir gün için `Tarih`,
bir yıl için `Yil` kullanın. Yeni İZSU servislerini sahte sunucuyla
test ederken `api.Client.OpenDataBaseURL` alanını ayarlayın.
Tramvay sefer sıklığında ise ilgili sefer kimliğini
`GetSeferSiklikList` metoduna gönderin.

## CBS JSON yanıtları

`core.OnemliYerWrapper[T]` artık canlı servisin `onemliyer` ve
`sayfadaki_kayitsayisi` anahtarlarını da çözümler. Kayıtlar
`Kayitlar` alanında yer alır. CBS listelerinde mevcut servis
davranışında ek sayfalama gerekmemektedir.

`DefaultOnemliYer`, büyük harfli ilçe ve mahalle alanlarını ve
metin biçimindeki sayısal kimlikleri çözümler. Boş veya `null`
kimlikler `nil`, geçersiz sayısal değerler hata olarak döner.

`core.DefaultOnemliYer` gömülü alanını kullanan özel veri tipleri,
bu tipin yeni `UnmarshalJSON` metodunu da devralır. Özel tipiniz
ek JSON alanları içeriyorsa kendi `UnmarshalJSON` metodunu
tanımlayın ve hem ortak alanların hem de kendi alanlarınızın
çözümlendiğini test edin.

## CSV verileri ve hata yönetimi

- Tipli CSV metotlarında başlıkta eksik bir sütun veya geçersiz
  sayısal/mantıksal değer artık hata oluşturur. Önceden sıfır
  değerlerle devam eden kodun hata durumunu ele aldığından emin olun.
- CSV başlığındaki UTF-8 BOM kaldırılır. Kısa satırların eksik
  alanları boş metinle tamamlanır, fazla alanlar yok sayılır.
  Hava kalitesi istasyonları ve Çiğli tramvayı durak mesafeleri
  virgülle ayrılmış dosyalar olarak çözümlenir.
- Boş bir CSV yanıtı için `client.GetCSV` artık `nil` dilim
  döndürebilir. Kayıt sayısını `len` ile kontrol edin.
- Büyük ESHOT CSV dosyaları için `AllHatGuzergahlari` ve
  `AllHareketSaatleri` metotları akış halinde kayıt verir.
  Her döngü adımında dönen hatayı kontrol edin.
- `*core.APIError` artık `URL`, `Body` ve `RetryAfter`
  alanlarını da içerir. `Error()` metni yanıt gövdesinden bir
  parça içerebilir. Tam hata metnini karşılaştıran kodda
  `errors.As` ile hata tipini ve `StatusCode` alanını kontrol edin.
- Vapur, hal fiyatları ve tarihli hava kalitesi sorgularındaki
  kullanıcı girdileri yol parçası olarak güvenli biçimde kaçışlanır.
  Metotlara ham değerleri verin. Boş değerler, `.` ve `..`
  yol parçaları kabul edilmez.

İsteğe bağlı yeniden deneme, yanıt boyutu sınırı ve test sunucusu
ayarları için [entegrasyon rehberine](integration.md) bakın.
