# Changelog

## [0.2.0](https://github.com/AtaCanYmc/izmir-open-data-go/compare/v0.1.0...v0.2.0) (2026-12-21)


### ⚠ BREAKING CHANGES

* **etkinlikler:** Etkinlikler.GetEtkinlikById returns *endpoints.IzmirEtkinlikDetay instead of *endpoints.IzmirEtkinlik. Venue information is a typed object, session information is in SeansListesi, and nullable detail fields are preserved.
* **vapur:** Vapur.GetHareketSaatleriByHat returns *endpoints.GunlukVapurPlani instead of []endpoints.VapurHatti to reflect the object-shaped API response.
* Izban.GetIstasyonList, Izban.GetHareketSaatleri, Vapur.GetHareketSaatleri, Vapur.GetCalismaGunleri and Otopark.GetUcretler return typed values instead of interface{} or map[string]interface{}.
* **eshot:** Eshot.GetYakinDurakList now returns []EshotYakinDurak instead of *core.OnemliYerWrapper[core.DefaultOnemliYer].
* **tramvay:** TramvaySeferSikligi.Aralik and TramvaySefer.Aralik are now float64 instead of int.
* **client:** `client.Client` is no longer comparable. Use pointer identity for comparisons or `*client.Client` as map keys.

### Features

* add Izum, Itfaiye, TuruncuCember and Tuvalet modules ([b96d5c4](https://github.com/AtaCanYmc/izmir-open-data-go/commit/b96d5c48414574410c27ab48cfb240c41effddf2))
* add LICENSE ([dfc15e1](https://github.com/AtaCanYmc/izmir-open-data-go/commit/dfc15e1d3d290a5212b1a15ca1c18a3d1772e196))
* add missing ESHOT, Metro and Iklim methods; type untyped results ([4d70ac8](https://github.com/AtaCanYmc/izmir-open-data-go/commit/4d70ac8f2f2a3977785301fc0689a1a02a2089ef))
* **ckan:** catalog and datastore endpoint with page iterator and dump ([144877c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/144877c9773f7ca8fd5548e593ecbab33fdddfdb))
* **client:** opt-in retries with backoff and Retry-After ([efce132](https://github.com/AtaCanYmc/izmir-open-data-go/commit/efce132860cf435d6f6ebcd9306ada0499104b32))
* **client:** shared request path, error body and Retry-After in APIError ([90f886c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/90f886cce43286dd52bc0401abff03b07df2c460))
* **client:** transport for the acikveriwapi Open Data API ([40ad713](https://github.com/AtaCanYmc/izmir-open-data-go/commit/40ad7137abdd03bb333651683fc2db126c153890))
* **csv:** stream CSV files, fail on bad values, fix two delimiters ([5b10112](https://github.com/AtaCanYmc/izmir-open-data-go/commit/5b101122d13fdf0db2d7c38d92d9577208cb0ec4))
* **izsu:** move dam status to the Open Data API, add missing methods ([666350b](https://github.com/AtaCanYmc/izmir-open-data-go/commit/666350b4948aa66065fca40f8779d79d4d63092d))


### Bug Fixes

* **core:** decode live CBS onemliyer payload ([4e8ab96](https://github.com/AtaCanYmc/izmir-open-data-go/commit/4e8ab96d077795a30a771a527a73f5e66c599eb3))
* **endpoints:** correct Otopark and IZBAN routes, deprecate Tramvay.GetSeferList ([778d598](https://github.com/AtaCanYmc/izmir-open-data-go/commit/778d5982aae9b320256b09f4fd8431e061441236))
* **eshot:** correct GetYakinDurakList query and result type ([e14603b](https://github.com/AtaCanYmc/izmir-open-data-go/commit/e14603b570f5bc49849223741482ddc601b529c6))
* **etkinlikler:** decode event detail responses ([26e2d1c](https://github.com/AtaCanYmc/izmir-open-data-go/commit/26e2d1c3fddfe544d9ab259f1717861ddfe5623a))
* format client User-Agent headers ([5e4b372](https://github.com/AtaCanYmc/izmir-open-data-go/commit/5e4b372d89a5bd99a1f5704dcc7d10fa04a99ac2))
* **izban:** send GetTarife httMi as true/false ([f09a647](https://github.com/AtaCanYmc/izmir-open-data-go/commit/f09a647b9f7b096d27983e42f44d8d14c2007898))
* **security:** escape and validate string path segments ([a329311](https://github.com/AtaCanYmc/izmir-open-data-go/commit/a329311e2b44db1dbd618cd2038ec6a0242dd61c))
* **tramvay:** decode fractional Aralik headways ([9b1f0ce](https://github.com/AtaCanYmc/izmir-open-data-go/commit/9b1f0ce599fdd0906d97eb024dbf1c412f2d093c))
* **vapur:** decode pier-based ferry timetables ([015801e](https://github.com/AtaCanYmc/izmir-open-data-go/commit/015801e1dcdc68dca6c7fde2f76888f6bf7e800f))
