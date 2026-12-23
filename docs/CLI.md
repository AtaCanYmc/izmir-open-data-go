[Back to README](../README.md)

# `izmir` CLI Reference

The `izmir` binary provides command-line access to İzmir Metropolitan Municipality Open Data services.

## Installation

Prebuilt binaries are not published yet. Install from source with Go 1.25.1 or newer:

```bash
git clone https://github.com/AtaCanYmc/izmir-open-data-go
cd izmir-open-data-go/cmd
go install ./izmir
```

The container image also contains the CLI:

```bash
docker run --rm --entrypoint izmir ghcr.io/atacanymc/izmir-open-data-go:main stats
```

## Global Flags

| Flag | Short | Default | Description |
| :--- | :--- | :--- | :--- |
| `--format` | `-f` | `table` | Output format: `table`, `json`, `ndjson`, `csv`, `markdown`, `geojson`. |
| `--where` | | `""` | Filter rows by exact `key=value` match. |
| `--select` | | `""` | Comma-separated list of fields to keep. |
| `--timeout` | | `30s` | Per-request timeout duration. |
| `--max-bytes` | | `10485760` | Maximum response body size in bytes (10 MiB). |

## Commands

| Command | Arguments | Flags | Description |
| :--- | :--- | :--- | :--- |
| `izmir get` | `<path>` | `--opendata` | Fetch JSON from `openapi.izmir.bel.tr/api/<path>` or `acikveriwapi.izmir.bel.tr/<path>`. |
| `izmir search` | `<query>` | `--rows`, `--start` | Search CKAN catalog datasets. |
| `izmir browse` | | `--limit`, `--org` | Browse recently updated CKAN datasets, optionally by organization. |
| `izmir inspect` | `<package-id>` | | Inspect a CKAN dataset and its resources. |
| `izmir datastore` | `<resource-id>` | `--q`, `--limit`, `--offset` | Query rows from a CKAN datastore resource. |
| `izmir stats` | | | Print CKAN package, organization, and tag counts. |
| `izmir health` | | | Check reachability and latency of Open API, Open Data API, and CKAN. |
| `izmir completion` | `bash\|zsh\|fish\|powershell` | | Generate shell completion scripts. |

## Examples

```bash
izmir health --format table
izmir search otopark --rows 10 --format csv
izmir get izsu/subeler --format ndjson
izmir get metro/istasyonlar --where Adi=Konak --format json
izmir get metro/istasyonlar --select Adi,Enlem,Boylam --format csv
izmir get AcikVeriIzsuApi/DamWellFacility --opendata --format json
izmir inspect mavi-bayrakli-plajlar --format json
```
