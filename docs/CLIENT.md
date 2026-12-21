[Back to README](../README.md)

# Client Reference (`client` Package)

The `client` package implements the stdlib-only HTTP transport layer shared by all 35 endpoint groups.

## Client Options

Construct a configured client with `izmir.New(opts...)` or `client.NewClient(opts...)`:

| Option | Purpose |
| :--- | :--- |
| `client.WithHTTPClient(hc)` | Replace the default `http.Client` (30s timeout) with a custom transport or mock. |
| `client.WithAPIKey(key)` | Send `Authorization: Bearer <key>` to `BaseURL` (`openapi.izmir.bel.tr/api/`). Never forwarded to CKAN, Open Data API, or CSV hosts. |
| `client.WithRetry(policy)` | Enable exponential backoff retries on `408`, `429`, `5xx`, and network errors, honoring `Retry-After` and `context.Context`. |
| `client.WithMaxResponseBytes(n)` | Cap response body reads to `n` bytes; larger payloads fail with `client.ErrResponseTooLarge`. |
| `client.WithLogger(logger)` | Emit structured `log/slog` request and error events. |

## Caching with `ETagTransport`

Wrap any `http.RoundTripper` with `client.NewETagTransport` to cache `GET` responses carrying an `ETag` header and replay cached bodies on `304 Not Modified`:

```go
hc := &http.Client{
	Timeout:   15 * time.Second,
	Transport: client.NewETagTransport(nil),
}
api := izmir.New(client.WithHTTPClient(hc))
```

## Transports

| Function | Backend | Notes |
| :--- | :--- | :--- |
| `client.Get[T]` | `BaseURL` | Decodes JSON; HTTP >= 400 returns `*core.APIError`. |
| `client.GetOpenData[T]` | `OpenDataBaseURL` | Decodes JSON; `"ok": false` envelope returns `*core.APIError`. |
| `client.GetOpenDataBytes` | `OpenDataBaseURL` | Returns raw bytes and `Content-Type` for dual JSON/CSV endpoints. |
| `client.GetCKAN[T]` | `CKANBaseURL` | Unwraps `{success, error, result}`; `success: false` returns `*core.CKANError`. |
| `client.GetCKANDump[T]` | `CKANDumpBaseURL` | Downloads a full CKAN datastore table. |
| `client.StreamCSV` / `client.GetCSV` | Absolute CSV URLs | Streams rows via `iter.Seq2`, drops UTF-8 BOM, pads short rows. |
