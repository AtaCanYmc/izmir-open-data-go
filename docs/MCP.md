[Back to README](../README.md)

# `izmir-mcp` Server Guide

`izmir-mcp` is a read-only Model Context Protocol (MCP) server built with the official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk/mcp`).

## Installation

Use one of these:

- **Prebuilt binary:** `izmir-mcp` ships in the same archive as the CLI. Follow the [installation steps](CLI.md#prebuilt-binaries).
- **Container image:** see below. `latest` is the newest release; use a version tag such as `0.4` to stay on one release line.
- **Source:** needs Go 1.25.1 or newer.

```bash
docker pull ghcr.io/atacanymc/izmir-open-data-go:latest
```

```bash
git clone https://github.com/AtaCanYmc/izmir-open-data-go
cd izmir-open-data-go/cmd
go install ./izmir-mcp
```

## Flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--http` | `""` | Listen address for Streamable HTTP transport (for example `:8080`, served at `/mcp`). Empty uses STDIO. |
| `--timeout` | `30s` | Upstream HTTP request timeout. |
| `--max-bytes` | `2097152` | Maximum upstream response size in bytes (2 MiB). |

## Running

STDIO mode (default, for desktop MCP clients):

```bash
izmir-mcp
```

Streamable HTTP mode:

```bash
izmir-mcp --http :8080
```

With Docker:

```bash
docker run --rm -i ghcr.io/atacanymc/izmir-open-data-go:latest
docker run --rm -p 8080:8080 ghcr.io/atacanymc/izmir-open-data-go:latest --http :8080
```

Example MCP client configuration for Docker (STDIO):

```json
{
  "mcpServers": {
    "izmir-open-data": {
      "command": "docker",
      "args": ["run", "--rm", "-i", "ghcr.io/atacanymc/izmir-open-data-go:latest"]
    }
  }
}
```

Example configuration for an installed binary (STDIO):

```json
{
  "mcpServers": {
    "izmir-open-data": {
      "command": "izmir-mcp",
      "args": ["--max-bytes", "2097152"]
    }
  }
}
```

## Read-Only Tools

All tools are annotated with `ReadOnlyHint: true` and enforce `--max-bytes` on upstream responses.

| Tool | Parameters | Description |
| :--- | :--- | :--- |
| `ckan_search_packages` | `query`, `rows` (default 10, max 50), `start` | Search CKAN datasets by keyword. |
| `ckan_get_package` | `id` | Fetch dataset metadata and resource URLs. |
| `ckan_search_datastore` | `resource_id`, `query`, `limit` (default 25, max 100), `offset` | Query rows from a CKAN datastore resource. |
| `izmir_get_openapi` | `path` | Read-only GET to `openapi.izmir.bel.tr/api/<path>`. |
| `izmir_get_opendata` | `path` | Read-only GET to `acikveriwapi.izmir.bel.tr/<path>`. |
| `izmir_nobetci_eczaneler` | *(none)* | List currently on-duty pharmacies in İzmir. |
| `izmir_yaklasan_otobusler` | `durak_id` | List ESHOT buses approaching a bus stop ID. |
| `izmir_baraj_durumu` | *(none)* | Fetch latest İzmir dam water volume, level, and occupancy. |
| `izmir_otopark_doluluk` | *(none)* | Fetch municipal car park capacities and live occupancy. |

## MCP Resources

| URI | MIME Type | Description |
| :--- | :--- | :--- |
| `izmir://catalog/summary` | `application/json` | CKAN package, organization, and tag counts. |
| `izmir://baraj/durum` | `application/json` | Latest İzmir dam water status from İZSU. |
| `izmir://eczaneler/nobetci` | `application/json` | Currently on-duty pharmacies across İzmir. |
