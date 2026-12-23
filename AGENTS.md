# AGENTS.md

Go client library for İzmir Metropolitan Municipality Open Data. No external dependencies, no `go.sum`; keep it stdlib-only.

## Layout

- `izmir.go` — root package `izmir`. Facade `Izmir` struct + `New(opts ...client.ClientOption)` wires all 35 endpoint fields. Adding an endpoint requires a new file in `endpoints/` **and** adding field + constructor call here.
- `endpoints/` — one file per service (`type XEndpoint struct { Client *client.Client }`), methods take `ctx context.Context` first. Turkish domain names; JSON tags mirror API casing exactly (e.g. `Adi`, `kayit_sayisi`, mixed PascalCase per upstream service). Nullable fields are pointers (`DefaultOnemliYer`, wrapper records).
- `client/` — transport layer with four distinct backends on `Client`:
  - `Get[T]` → JSON from `BaseURL` (`openapi.izmir.bel.tr/api/`), supports `WithAPIKey` Bearer + `WithHTTPClient`.
  - `GetCKAN[T]` → `CKANBaseURL` (`acikveri.bizizmir.com/api/3/action/`), unwraps `{success, error, result}` envelope; errors are `*core.CKANError`. `GetCKANDump[T]` reads a whole datastore table from `CKANDumpBaseURL`. Typed datastore access lives in `endpoints/ckan.go` (`SearchDatastore[T]`, `AllDatastoreRecords[T]`); new CKAN-backed endpoints should use those.
  - `GetOpenData[T]` → `OpenDataBaseURL` (`acikveriwapi.izmir.bel.tr/`), the newer Open Data API (İZSU and others). Decodes the whole response into `T`; an `"ok": false` envelope becomes `*core.APIError`. Query values go in a params map, never in the path.
  - `StreamCSV` → `iter.Seq2[map[string]string, error]` keyed by header, read row by row (BOM dropped, short rows padded with ""); `GetCSV` collects it into `[]map[string]string`. Endpoints map rows with `fetchCSV`/`streamCSV` and the `csvRow` helpers in `endpoints/csvrow.go`, which fail on malformed values and on columns missing from the header. Delimiter differs per source: usually `;`, but Metro, the air-quality stations and the Çiğli tram file use `,`. Check a new file's header before picking one.
  - CSV endpoints use hardcoded absolute `openfiles.izmir.bel.tr` / `acikveri.bizizmir.com` URLs, so overriding `BaseURL` in tests does not intercept them.
- `core/` — shared structs and `APIError`/`CKANError`.
- `site/` — separate Go module that builds the GitHub Pages site from `docs/*.md` (`make site`, `make site-test`). Its build fails if `docs/endpoints.md` misses an exported endpoint method, a service is not in `themes`, or a doc is not in `newDocGroups` (both in `site/main.go`). `.github/workflows/pages.yml` tests it on PRs and deploys from `main`.
- `docs/`, `README.md` — Turkish prose; keep in sync when adding public endpoints (`docs/endpoints.md` lists all methods). Code comments are English.

## Commands

```bash
gofmt -w .
go vet ./...
go test -short ./...      # unit tests only (CI mode)
go test ./endpoints -run TestEshotGetDuragaYaklasanOtobusList   # single test

cd examples/temel_kullanim && go build .   # CI verifies example compiles
```

- `tests/live_test.go` hits the real API and is skipped only with `-short`. Always use `-short` unless intentionally testing live endpoints.
- CI runs `gofmt -l .` (fails on any diff), `go vet ./...`, `go test -v -short -race ./...` on Go 1.25.x and stable, the example build, and a lint job with pinned `staticcheck` and `govulncheck`. Actions are pinned to commit SHAs (Dependabot updates them). `make ci` runs the same checks locally; `make lint` runs only the linters; `make test-one TEST_PATTERN=TestName` filters tests; `make cover` shows coverage.
- Unit tests use `httptest.NewServer` plus `client.WithHTTPClient(mockServer.Client())` and set `BaseURL` to the mock URL. For CSV endpoints, because URLs are hardcoded, intercept via a custom `HTTPClient`/`RoundTripper` instead of `BaseURL`.

## Gotchas

- `go.mod` and the CI matrix require Go 1.25.1; README advertises Go 1.25+.
- `Get` and `GetCKAN` return `core.APIError` for HTTP >= 400; `GetCKAN` also returns `*core.CKANError` when `success` is false.
