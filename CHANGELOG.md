# Changelog

## [0.3.0](https://github.com/AtaCanYmc/izmir-open-data-go/compare/v0.2.0...v0.3.0) (2026-12-21)


### Features

* add izmir CLI, izmir-mcp server, GoReleaser, and governance docs ([756e185](https://github.com/AtaCanYmc/izmir-open-data-go/commit/756e185c8b54144dc55fd4ef7d50ee20376aaf67))
* add izmir CLI, izmir-mcp server, GoReleaser, and governance docs ([f446509](https://github.com/AtaCanYmc/izmir-open-data-go/commit/f446509cb7ba0ae468981e483a0b8d5ff4ab2e24))
* add slog logger, ETag cache transport, GeoJSON helpers, and GHCR workflow ([fc82d08](https://github.com/AtaCanYmc/izmir-open-data-go/commit/fc82d08781336e3deb187abc6377b3adfa2e707a))
* add slog logger, ETag cache transport, GeoJSON helpers, and GHCR workflow ([779b117](https://github.com/AtaCanYmc/izmir-open-data-go/commit/779b1178d27eb9e6b7291cfa2d3027204dee7945))
* **cmd:** add izmir browse command and MCP Resources ([3d008d0](https://github.com/AtaCanYmc/izmir-open-data-go/commit/3d008d0b834c820302b9487e6acd5487cdda3dd3))
* **cmd:** add izmir browse command and MCP Resources ([31d5946](https://github.com/AtaCanYmc/izmir-open-data-go/commit/31d5946aea58d1e58ee8119eca1908561adb3d57))
* **cmd:** add markdown/geojson outputs, --where/--select, domain MCP tools, and GoReleaser workflow ([74bf28e](https://github.com/AtaCanYmc/izmir-open-data-go/commit/74bf28e5fa52562c05a9e4cf7b70c39f2b3d30ac))
* **cmd:** add markdown/geojson outputs, --where/--select, domain MCP tools, and GoReleaser workflow ([267a001](https://github.com/AtaCanYmc/izmir-open-data-go/commit/267a0018729501d756331a3b10d5a1c91c7e0d9d))
* complete roadmap P1 endpoints, cancellation tests, and contract suite ([b2dd246](https://github.com/AtaCanYmc/izmir-open-data-go/commit/b2dd246d053dff18f2e34b7ca553d7419834fee4))
* complete roadmap P1 endpoints, cancellation tests, and contract suite ([c6a91b4](https://github.com/AtaCanYmc/izmir-open-data-go/commit/c6a91b4edbde1c7b50435ede1d8a1cd669dacb68))
* **models:** add verified fields to Eczane, IzsuTesis, and CKAN models ([166393f](https://github.com/AtaCanYmc/izmir-open-data-go/commit/166393f4d790887589bada1cf6b1d5ffa46238ff))
* **models:** add verified fields to Eczane, IzsuTesis, and CKAN models ([ca5da43](https://github.com/AtaCanYmc/izmir-open-data-go/commit/ca5da43713c23d6b0e6f15c2f1b6b68e81617f19))
* sync v0.3.0 endpoint docs, bound ETagTransport cache, and add izmir CLI tests ([f4faf86](https://github.com/AtaCanYmc/izmir-open-data-go/commit/f4faf8687af48fb5b1fc302c2a36e03b956dc2f4))
* sync v0.3.0 endpoint docs, bound ETagTransport cache, and add izmir CLI tests ([e68f6b7](https://github.com/AtaCanYmc/izmir-open-data-go/commit/e68f6b7d31df43538e9c33c092118efea60526d6))
* **tramvay:** add typed planned trips CSV model and concurrent streaming example ([183b5ed](https://github.com/AtaCanYmc/izmir-open-data-go/commit/183b5ed083cc021e92795b39e3accb793f113ea2))
* **tramvay:** add typed planned trips CSV model and concurrent streaming example ([666d5fb](https://github.com/AtaCanYmc/izmir-open-data-go/commit/666d5fb50d26cf4d0167455dc41e536169bf888f))
* **vapur:** add typed VapurDetay CSV model and v0.3.0 migration notes ([e5ec2af](https://github.com/AtaCanYmc/izmir-open-data-go/commit/e5ec2afc7d74661d51a9574a88a4da4090968583))
* **vapur:** add typed VapurDetay CSV model and v0.3.0 migration notes ([77d7706](https://github.com/AtaCanYmc/izmir-open-data-go/commit/77d77069e3ad7205335b82b9ff919c1fe4a38877))


### Bug Fixes

* **ckan:** harden datastore pagination and iteration ([f2c6637](https://github.com/AtaCanYmc/izmir-open-data-go/commit/f2c66370f8be31c12c811b3a375b0cfa2fe3ec41))
* **ckan:** harden datastore pagination and iteration ([c2915e9](https://github.com/AtaCanYmc/izmir-open-data-go/commit/c2915e923070882afc0e2ecdfb0136e29abcc844))
* **client:** enforce JSON response limits through EOF ([32c2d64](https://github.com/AtaCanYmc/izmir-open-data-go/commit/32c2d64abd7e56d1d611fc200aca40025b561302))
* **client:** enforce JSON response limits through EOF ([0be0af7](https://github.com/AtaCanYmc/izmir-open-data-go/commit/0be0af79d438f78a69286c3e5c2ae5d7e9f9cc51))
* **client:** preserve context errors during retries ([2d39c6a](https://github.com/AtaCanYmc/izmir-open-data-go/commit/2d39c6a2745e6933357045c50fd76d74273274ed))
* **client:** preserve context errors during retries ([4953d1a](https://github.com/AtaCanYmc/izmir-open-data-go/commit/4953d1a35bf5b5b81c41b517c9f703faff5d36b6))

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
