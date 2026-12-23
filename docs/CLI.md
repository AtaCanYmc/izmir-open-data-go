[Back to README](../README.md)

# `izmir` CLI Reference

The `izmir` binary provides command-line access to İzmir Metropolitan Municipality Open Data services.

## Installation

### Prebuilt binaries

Each release has archives for Linux, macOS and Windows on amd64 and arm64. Every archive contains both `izmir` and `izmir-mcp`.

On Linux and macOS, download the archive for your machine, verify its checksum and unpack it:

<!-- x-release-please-start-version -->

```bash
VERSION=0.4.0
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
FILE="izmir-open-data-go_${VERSION}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/AtaCanYmc/izmir-open-data-go/releases/download/v${VERSION}"
curl -fsSLO "$URL/$FILE"
curl -fsSL "$URL/checksums.txt" | grep "$FILE" | shasum -a 256 -c
tar -xzf "$FILE" izmir izmir-mcp
```

<!-- x-release-please-end -->

Then move both files to a directory on your `PATH`:

```bash
sudo install izmir izmir-mcp /usr/local/bin/
```

On Windows, download the `.zip` for your machine from the [latest release](https://github.com/AtaCanYmc/izmir-open-data-go/releases/latest) and unpack `izmir.exe` and `izmir-mcp.exe` to a directory on your `PATH`.

The binaries are not signed with a developer certificate, so macOS may block a copy downloaded with a browser. The commands above avoid that.

### From source

With Go 1.25.1 or newer:

```bash
git clone https://github.com/AtaCanYmc/izmir-open-data-go
cd izmir-open-data-go/cmd
go install ./izmir
```

### Container image

The image runs the MCP server by default and also contains the CLI:

```bash
docker run --rm --entrypoint izmir ghcr.io/atacanymc/izmir-open-data-go:latest stats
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
