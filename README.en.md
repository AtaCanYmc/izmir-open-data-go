<p align="center">
  <img src="https://raw.githubusercontent.com/AtaCanYmc/izmir-open-data-py/main/assets/logo.png" width="300" alt="İzmir Open Data">
</p>

<h1 align="center">İzmir Open Data Go Client</h1>

<p align="center">Zero-dependency Go SDK, CLI, and MCP server for İzmir Metropolitan Municipality Open Data services.</p>

<p align="center">
  <a href="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml">
    <img src="https://github.com/AtaCanYmc/izmir-open-data-go/actions/workflows/ci.yml/badge.svg" alt="CI">
  </a>
  <a href="https://go.dev">
    <img src="https://img.shields.io/badge/Go-1.25.1+-00ADD8.svg?logo=go&logoColor=white" alt="Go 1.25.1+">
  </a>
  <a href="https://pkg.go.dev/github.com/AtaCanYmc/izmir-open-data-go">
    <img src="https://pkg.go.dev/badge/github.com/AtaCanYmc/izmir-open-data-go.svg" alt="Go Reference">
  </a>
  <a href="README.md">
    <img src="https://img.shields.io/badge/lang-Türkçe-red.svg" alt="Türkçe">
  </a>
</p>

## Overview

`izmir.New` exposes 35 service groups through a single client. The core SDK module depends only on the Go standard library and requires Go 1.25.1 or newer. Every request method accepts `context.Context`. The CLI (`izmir`) and read-only MCP server (`izmir-mcp`) live in an isolated [`cmd/`](cmd/README.md) module.

## Table of Contents

- [Quick Start](#quick-start)
- [API and Architecture](#api-and-architecture)
- [Repository Layout](#repository-layout)
- [CLI and MCP Server](#cli-and-mcp-server)
- [Testing and Development](#testing-and-development)
- [Documentation](#documentation)
- [License](#license)

## Quick Start

Install the module:

```bash
go get github.com/AtaCanYmc/izmir-open-data-go
```

Fetch hospital records:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	api := izmir.New()
	hastaneler, err := api.Saglik.GetHastanelerList(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d hospital records fetched\n", hastaneler.KayitSayisi)
}
```

## API and Architecture

`izmir.New` wires all 35 endpoint groups to a shared `client.Client` instance. The `client` package handles four upstream transports.

```mermaid
flowchart LR
    app["Application"] --> facade["izmir.New"]
    facade --> endpoints["Endpoint groups"]
    endpoints --> client["client.Client"]
    client --> openapi["Open API"]
    client --> opendata["Open Data API"]
    client --> ckan["CKAN"]
    client --> csv["CSV"]
```

| Backend | Typical datasets |
| :--- | :--- |
| Open API | Hospitals, pharmacies, live transit feeds |
| Open Data API | Dam water status, water quality reports, suspended bills |
| CKAN | Dataset catalog, paginated datastore queries, full table dumps |
| CSV | ESHOT bus routes, timetables, stop lists |

Large ESHOT CSV files stream row by row via `AllHatGuzergahlari` and `AllHareketSaatleri`. CKAN datastore tables iterate across pages via `endpoints.AllDatastoreRecords[T]`. See the [integration guide](docs/integration.md) for timeouts, optional retries, and response size caps.

See the [endpoint catalog](docs/endpoints.md) for the full method list.

## Repository Layout

```text
.
├── client/                  # HTTP transport layer (Open API, Open Data API, CKAN, CSV)
├── core/                    # Shared types and APIError / CKANError
├── endpoints/               # 35 service groups and unit tests
├── cmd/                     # Isolated Go module: izmir CLI and izmir-mcp server
├── docs/                    # Guides and reference documentation
├── examples/temel_kullanim/ # Compilable example program
├── tests/                   # Live API and integration tests
└── izmir.go                 # Main Izmir facade and New constructor
```

## CLI and MCP Server

The `cmd/` directory is a separate Go module so Cobra and the MCP Go SDK do not enter the root SDK dependency graph.

```bash
cd cmd
go run ./izmir health
go run ./izmir search otopark --format table
go run ./izmir-mcp
```

### Quick Start (Docker / GHCR)

```bash
docker pull ghcr.io/atacanymc/izmir-open-data-go:main
docker run --rm -i ghcr.io/atacanymc/izmir-open-data-go:main
docker run --rm -p 8080:8080 ghcr.io/atacanymc/izmir-open-data-go:main --http :8080
```

See [docs/CLI.md](docs/CLI.md) for CLI commands and output formats, and [docs/MCP.md](docs/MCP.md) for STDIO and Streamable HTTP server configuration.

## Testing and Development

Run unit tests without hitting live APIs:

```bash
go test -short -race ./...
```

Run all local CI checks:

```bash
make ci
```

Run `cmd/` module tests:

```bash
cd cmd && go test -race ./...
```

## Documentation

- [Integration guide (TR)](docs/integration.md)
- [Endpoint catalog (TR)](docs/endpoints.md)
- [CLI reference](docs/CLI.md)
- [MCP server](docs/MCP.md)
- [Example usage (TR)](docs/examples.md)
- [v0.2.0 migration notes (TR)](docs/migration-v0.2.0.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)
- [Roadmap](ROADMAP.md)

## License

Apache License 2.0. See [`LICENSE`](LICENSE) for details.
