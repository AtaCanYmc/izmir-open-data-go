# Changelog

## [0.2.0](https://github.com/AtaCanYmc/izmir-open-data-go/compare/v0.1.0...v0.2.0) (2026-12-21)


### ⚠ BREAKING CHANGES

* **etkinlikler:** Etkinlikler.GetEtkinlikById returns *endpoints.IzmirEtkinlikDetay instead of *endpoints.IzmirEtkinlik. Venue information is a typed object, session information is in SeansListesi, and nullable detail fields are preserved.
* **vapur:** Vapur.GetHareketSaatleriByHat returns *endpoints.GunlukVapurPlani instead of []endpoints.VapurHatti to reflect the object-shaped API response.
* Izban.GetIstasyonList, Izban.GetHareketSaatleri, Vapur.GetHareketSaatleri, Vapur.GetCalismaGunleri and Otopark.GetUcretler return typed values instead of interface{} or map[string]interface{}.
* **eshot:** Eshot.GetYakinDurakList now returns []EshotYakinDurak instead of *core.OnemliYerWrapper[core.DefaultOnemliYer].
* **tramvay:** TramvaySeferSikligi.Aralik and TramvaySefer.Aralik are now float64 instead of int.

### Features

* add Izum, Itfaiye, TuruncuCember and Tuvalet modules ([f5d8c3c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/f5d8c3c1b85a09227267a5d34060998a875225e5))
* add Izum, Itfaiye, TuruncuCember and Tuvalet modules ([b96d5c4](https://github.com/AtaCanYmc/izmir-open-data-go/commit/b96d5c48414574410c27ab48cfb240c41effddf2))
* add LICENSE ([dfc15e1](https://github.com/AtaCanYmc/izmir-open-data-go/commit/dfc15e1d3d290a5212b1a15ca1c18a3d1772e196))
* add missing ESHOT, Metro and Iklim methods; type untyped results ([4d70ac8](https://github.com/AtaCanYmc/izmir-open-data-go/commit/4d70ac8f2f2a3977785301fc0689a1a02a2089ef))
* **ckan:** catalog and datastore endpoint with page iterator and dump ([681625d](https://github.com/AtaCanYmc/izmir-open-data-go/commit/681625d1d4196c22e259312c0f0da3f6f90da83f))
* **ckan:** catalog and datastore endpoint with page iterator and dump ([144877c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/144877c9773f7ca8fd5548e593ecbab33fdddfdb))
* **client:** opt-in retries with backoff and Retry-After ([0a2a94c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/0a2a94caf93878392a87a12880466b2b1d8b356c))
* **client:** opt-in retries with backoff and Retry-After ([efce132](https://github.com/AtaCanYmc/izmir-open-data-go/commit/efce132860cf435d6f6ebcd9306ada0499104b32))
* **client:** shared request path, error body and Retry-After in APIError ([7944ebd](https://github.com/AtaCanYmc/izmir-open-data-go/commit/7944ebdd0b2a4cf8c8dad7ca45fabbd7ea9b093b))
* **client:** shared request path, error body and Retry-After in APIError ([90f886c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/90f886cce43286dd52bc0401abff03b07df2c460))
* **client:** transport for the acikveriwapi Open Data API ([e861326](https://github.com/AtaCanYmc/izmir-open-data-go/commit/e861326b88b18ef05235788af288ff8d9484645d))
* **client:** transport for the acikveriwapi Open Data API ([40ad713](https://github.com/AtaCanYmc/izmir-open-data-go/commit/40ad7137abdd03bb333651683fc2db126c153890))
* **csv:** stream CSV files, fail on bad values, fix two delimiters ([44a20d6](https://github.com/AtaCanYmc/izmir-open-data-go/commit/44a20d61f362270cba7361252861521324d90ea9))
* **csv:** stream CSV files, fail on bad values, fix two delimiters ([5b10112](https://github.com/AtaCanYmc/izmir-open-data-go/commit/5b101122d13fdf0db2d7c38d92d9577208cb0ec4))
* **izsu:** move dam status to the Open Data API, add missing methods ([30f881c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/30f881c90cb5d899a4ee0638ec048ec689ec422c))
* **izsu:** move dam status to the Open Data API, add missing methods ([666350b](https://github.com/AtaCanYmc/izmir-open-data-go/commit/666350b4948aa66065fca40f8779d79d4d63092d))


### Bug Fixes

* **core:** decode live CBS onemliyer payload ([5d4a9fd](https://github.com/AtaCanYmc/izmir-open-data-go/commit/5d4a9fd8095bae0c217834f659e1efd2fad88467))
* **core:** decode live CBS onemliyer payload ([4e8ab96](https://github.com/AtaCanYmc/izmir-open-data-go/commit/4e8ab96d077795a30a771a527a73f5e66c599eb3))
* **endpoints:** correct Otopark and IZBAN routes, deprecate Tramvay.GetSeferList ([76636f0](https://github.com/AtaCanYmc/izmir-open-data-go/commit/76636f069d8efe2f072d96c3cf02ff05a3c5c1e1))
* **endpoints:** correct Otopark and IZBAN routes, deprecate Tramvay.GetSeferList ([778d598](https://github.com/AtaCanYmc/izmir-open-data-go/commit/778d5982aae9b320256b09f4fd8431e061441236))
* **eshot:** correct GetYakinDurakList query and result type ([e14603b](https://github.com/AtaCanYmc/izmir-open-data-go/commit/e14603b570f5bc49849223741482ddc601b529c6))
* **etkinlikler:** decode event detail responses ([26e2d1c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/26e2d1c3fddfe544d9ab259f1717861ddfe5623a))
* format client User-Agent headers ([5e4b372](https://github.com/AtaCanYmc/izmir-open-data-go/commit/5e4b372d89a5bd99a1f5704dcc7d10fa04a99ac2))
* **izban:** send GetTarife httMi as true/false ([7486df3](https://github.com/AtaCanYmc/izmir-open-data-go/commit/7486df3dd2f9b4becaf7e5bb50ba03decdff57fd))
* **izban:** send GetTarife httMi as true/false ([f09a647](https://github.com/AtaCanYmc/izmir-open-data-go/commit/f09a647b9f7b096d27983e42f44d8d14c2007898))
* **security:** escape and validate string path segments ([429c6ff](https://github.com/AtaCanYmc/izmir-open-data-go/commit/429c6ffed25c8f39abd6077d8b33665ad02e9236))
* **security:** escape and validate string path segments ([a329311](https://github.com/AtaCanYmc/izmir-open-data-go/commit/a329311e2b44db1dbd618cd2038ec6a0242dd61c))
* **tramvay:** decode fractional Aralik headways ([9b1f0ce](https://github.com/AtaCanYmc/izmir-open-data-go/commit/9b1f0ce599fdd0906d97eb024dbf1c412f2d093c))
* **vapur:** decode pier-based ferry timetables ([015801e](https://github.com/AtaCanYmc/izmir-open-data-go/commit/015801e1dcdc68dca6c7fde2f76888f6bf7e800f))
