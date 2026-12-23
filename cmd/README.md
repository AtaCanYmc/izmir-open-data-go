[Back to root repository](../README.md)

# cmd Module (`izmir` CLI and `izmir-mcp` Server)

This directory is an independent Go module (`github.com/AtaCanYmc/izmir-open-data-go/cmd`) that packages the command-line tool and the Model Context Protocol (MCP) server. Keeping it separate preserves the zero-dependency guarantee of the root SDK module.

## Binaries

| Binary | Entry Point | Purpose |
| :--- | :--- | :--- |
| `izmir` | `./izmir` | CLI for querying Open API, Open Data API, and CKAN datasets as `table`, `json`, `ndjson`, `csv`, `markdown`, or `geojson`. |
| `izmir-mcp` | `./izmir-mcp` | Read-only MCP server supporting STDIO (default) and Streamable HTTP (`/mcp`). |

To install a release build, see the [CLI Reference](../docs/CLI.md#installation).

## Build

```bash
cd cmd
go build ./izmir
go build ./izmir-mcp
```

Run tests:

```bash
cd cmd
go test -race ./...
```

## Documentation

- [CLI Reference](../docs/CLI.md)
- [MCP Server Guide](../docs/MCP.md)
