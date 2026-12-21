[Back to README](../README.md)

# `izmir-mcp` Server Guide

`izmir-mcp` is a read-only Model Context Protocol (MCP) server built with the official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk/mcp`).

## Installation

```bash
cd cmd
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

Example MCP client configuration (STDIO):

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
