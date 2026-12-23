<p align="center"><img src="assets/routes.svg" width="960" alt="ESHOT bus routes around the Gulf of İzmir, with airport line 200 in orange"></p>

<h1 align="center">İzmir Open Data Go</h1>

<p align="center">A Go SDK with no external dependencies, a command-line tool and an MCP server for the open data services of İzmir Metropolitan Municipality.</p>

<p align="center">
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml"><img src="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/releases/latest"><img src="https://img.shields.io/github/v/release/AtaCanYmc/izmir-open-data-go" alt="Latest release"></a>
  <a href="https://pkg.go.dev/github.com/AtaCanYmc/izmir-open-data-go"><img src="https://pkg.go.dev/badge/github.com/AtaCanYmc/izmir-open-data-go.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AtaCanYmc/izmir-open-data-go" alt="Apache 2.0"></a>
</p>

<p align="center">
  <a href="https://atacanymc.com.tr/izmir-open-data-go/en/">Website</a> ·
  <a href="docs/CLIENT.md">Client reference</a> ·
  <a href="docs/endpoints.md">Methods</a> ·
  <a href="README.md">Türkçe</a>
</p>

One client reaches ESHOT buses, the metro, İZBAN trains and ferries, dam levels, on-duty pharmacies, car parks and the city's data catalogue. All 35 service groups return typed Go structs. The map above was [drawn](site/routemap/main.go) from ESHOT routes read with this SDK.

Method names follow the Turkish names of the city's services.

## Install

Go 1.25.1 or newer is required.

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

## First request

The latest dam occupancy rates:

```go
package main

import (
	"context"
	"fmt"
	"log"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
	"github.com/AtaCanYmc/izmir-open-data-go/endpoints"
)

func main() {
	api := izmir.New()
	status, err := api.Izsu.GetBarajSuDurumu(context.Background(), endpoints.IzsuBarajSuDurumuOptions{})
	if err != nil {
		log.Fatal(err)
	}
	for _, dam := range status.Data {
		if name := dam.DamWellFacility.Name; name != nil {
			fmt.Printf("%-30s %.2f%%\n", *name, dam.OccupancyRate)
		}
	}
}
```

Output on 24 December 2026:

```text
Tahtalı Barajı                 38.77%
Balçova Barajı                 32.17%
Ürkmez Barajı                  63.61%
Gördes Barajı                  25.97%
Alaçatı Kutlu Aktaş Barajı     55.94%
```

## Stream large files

The ESHOT route file has 572,164 rows. `AllHatGuzergahlari` yields rows as they download and peaks at 4 MiB of heap; loading the same file with `GetHatGuzergahlari` takes 58 MiB.

```go
for point, err := range api.Eshot.AllHatGuzergahlari(ctx) {
	if err != nil {
		return err
	}
	if point.HatNo == 200 {
		fmt.Println(point.Enlem, point.Boylam)
	}
}
```

For CKAN tables, `endpoints.AllDatastoreRecords[T]` does the same and walks the pages for you.

## Expect failures

Retries are off by default. Once enabled, network errors and 408, 429 and transient 5xx responses are retried with growing delays:

```go
api := izmir.New(client.WithRetry(client.RetryPolicy{MaxRetries: 3}))

_, err := api.Eczaneler.GetNobetciList(ctx)
var apiErr *core.APIError
if errors.As(err, &apiErr) {
	log.Printf("%d %s: %s", apiErr.StatusCode, apiErr.URL, apiErr.Body)
}
```

The [client reference](docs/CLIENT.md) covers logging, caching and response size caps.

## Where the data comes from

| Source | Example data |
| :--- | :--- |
| Open API | Approaching buses, on-duty pharmacies, health and public institutions |
| Open Data API | Dam water status, water quality reports, suspended bills |
| CKAN | Data catalogue, parking fees, traffic measurements |
| CSV files | ESHOT lines, stops, routes and timetables |

<img src="assets/architecture-en.svg" alt="Architecture: an application calls four data sources through izmir.New, the endpoint groups and a shared client" width="960">

## CLI and MCP server

Both tools live in the separate [`cmd/`](cmd/README.md) module, which keeps the SDK free of dependencies. The [latest release](https://github.com/AtaCanYmc/izmir-open-data-go/releases/latest) has prebuilt archives for Linux, macOS and Windows, each containing both tools. To install from a terminal, follow the [installation steps](docs/CLI.md#installation).

You can also build from source with Go:

```bash
git clone https://github.com/AtaCanYmc/izmir-open-data-go
cd izmir-open-data-go/cmd
go install ./izmir ./izmir-mcp
```

Then:

```bash
izmir search otopark --rows 3
izmir get metro/istasyonlar --select Adi,Enlem,Boylam --format csv
```

The MCP server also runs from Docker with nothing to install:

```bash
docker run --rm -i ghcr.io/atacanymc/izmir-open-data-go:latest
```

Details: [CLI reference](docs/CLI.md), [MCP guide](docs/MCP.md).

## Documentation

| Document | Contents |
| :--- | :--- |
| [Client reference](docs/CLIENT.md) | Client options, ETag cache and transports |
| [Methods](docs/endpoints.md) | Every service and signature (Turkish) |
| [Integration guide](docs/integration.md) | Context, retries, errors, streaming, paging and testing (Turkish) |
| [Examples](docs/examples.md) | Runnable programs (Turkish) |
| Migration notes | [v0.3.0](docs/migration-v0.3.0.md), [v0.2.0](docs/migration-v0.2.0.md) (Turkish) |
| Project | [Contributing](CONTRIBUTING.md), [roadmap](ROADMAP.md), [security](SECURITY.md), [changelog](CHANGELOG.md) |

The same data in other languages: [Python](https://github.com/AtaCanYmc/izmir-open-data-py), [TypeScript](https://github.com/AtaCanYmc/izmir-open-data-js).

## License

[Apache License 2.0](LICENSE)
