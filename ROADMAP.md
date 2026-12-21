# Roadmap — İzmir Open Data Go

This roadmap reflects the verified state of `origin/main` (`166393f`). It sets direction and scope without date commitments. The root Go SDK module (`go.mod`, no `go.sum`) remains strictly standard-library-only; CLI and MCP binaries live in the isolated `cmd/` module (`cmd/go.mod`).

## Current Status

- **Latest release:** [`v0.2.0`](https://github.com/AtaCanYmc/izmir-open-data-go/releases/tag/v0.2.0) (Release PR [#3](https://github.com/AtaCanYmc/izmir-open-data-go/pull/3) merged; `.release-please-manifest.json` at `0.2.0`).
- **Pending release:** PR [#27](https://github.com/AtaCanYmc/izmir-open-data-go/pull/27) (`chore(main): release 0.3.0`) is open on `release-please--branches--main`.
- **Previously local P0 fixes verified merged & released in `v0.2.0`:**
  - `Vapur.GetHareketSaatleriByHat` returning `*GunlukVapurPlani` (PR [#23](https://github.com/AtaCanYmc/izmir-open-data-go/pull/23), `codex/fix-vapur-pier-timetable`).
  - `Etkinlikler.GetEtkinlikById` returning `*IzmirEtkinlikDetay` (PR [#24](https://github.com/AtaCanYmc/izmir-open-data-go/pull/24), `codex/fix-event-detail`).
  - `v0.2.0` migration guide (`docs/migration-v0.2.0.md`, PR [#25](https://github.com/AtaCanYmc/izmir-open-data-go/pull/25)).
- **Merged on `main` since `v0.2.0`:** PRs [#26](https://github.com/AtaCanYmc/izmir-open-data-go/pull/26), [#28](https://github.com/AtaCanYmc/izmir-open-data-go/pull/28)–[#41](https://github.com/AtaCanYmc/izmir-open-data-go/pull/41) covering JSON/CKAN/retry hardening, new ESHOT/İZSU/Plaj endpoints, typed CSV models, 35-service contract tests, `slog` logging, `ETag` caching, GeoJSON helpers, `cmd/` CLI + MCP server, GoReleaser, GHCR packages, and CI/doc governance.

## Next PR

**`docs(endpoints): sync v0.3.0 typed CSV methods and finalize v0.3.0 release readiness`**

- **Scope:** Add `Vapur.GetDetayListTyped` and `Tramvay.GetPlanlananSeferSayilariTyped` to `docs/endpoints.md`, verify `apidiff` against `v0.2.0` reports zero incompatible changes, and prepare PR [#27](https://github.com/AtaCanYmc/izmir-open-data-go/pull/27) (`v0.3.0`) for merge.
- **Acceptance criteria:**
  - `docs/endpoints.md` lists every public method added since `v0.2.0`.
  - `apidiff -incompatible` between `v0.2.0` and `HEAD` exits clean for `.`, `./client`, `./core`, and `./endpoints`.
  - `make ci` and `cd cmd && go test -race ./...` pass.

---

## P0 — Release Blockers

### 1. v0.2.0 Data Correctness & Migration Notes
- **Status:** `Merged` (released in `v0.2.0`, PRs [#23](https://github.com/AtaCanYmc/izmir-open-data-go/pull/23), [#24](https://github.com/AtaCanYmc/izmir-open-data-go/pull/24), [#25](https://github.com/AtaCanYmc/izmir-open-data-go/pull/25), [#3](https://github.com/AtaCanYmc/izmir-open-data-go/pull/3))
- **Priority:** P0
- **Rationale:** Fixed breaking response decoding mismatches for pier-based ferry timetables and event details with regression fixtures and migration notes.
- **Dependencies:** None.
- **Acceptance criteria:** Merged to `main`, tagged `v0.2.0`, documented in `docs/migration-v0.2.0.md`.
- **Files:** `endpoints/vapur.go`, `endpoints/etkinlikler.go`, `docs/migration-v0.2.0.md`.

### 2. v0.3.0 Release Gate & Endpoint Catalog Sync
- **Status:** `In Progress` (PR [#27](https://github.com/AtaCanYmc/izmir-open-data-go/pull/27) open)
- **Priority:** P0
- **Rationale:** Ensure `v0.3.0` ships with complete endpoint documentation (`GetDetayListTyped`, `GetPlanlananSeferSayilariTyped`), verified backwards compatibility (`apidiff`), and accurate changelog/migration notes.
- **Dependencies:** PRs [#26](https://github.com/AtaCanYmc/izmir-open-data-go/pull/26)–[#41](https://github.com/AtaCanYmc/izmir-open-data-go/pull/41) (all merged).
- **Acceptance criteria:** `docs/endpoints.md` synced; `apidiff` clean against `v0.2.0`; CI green on PR [#27](https://github.com/AtaCanYmc/izmir-open-data-go/pull/27); `v0.3.0` tag published.
- **Files:** `docs/endpoints.md`, `docs/migration-v0.3.0.md`, `.release-please-manifest.json`.

---

## P1 — Reliability

### 3. Transport, Decoding, Retry, and Cancellation Hardening
- **Status:** `Merged` (PRs [#26](https://github.com/AtaCanYmc/izmir-open-data-go/pull/26), [#28](https://github.com/AtaCanYmc/izmir-open-data-go/pull/28), [#29](https://github.com/AtaCanYmc/izmir-open-data-go/pull/29), [#30](https://github.com/AtaCanYmc/izmir-open-data-go/pull/30), [#32](https://github.com/AtaCanYmc/izmir-open-data-go/pull/32))
- **Priority:** P1
- **Rationale:** Enforced JSON response byte limits through EOF, hardened CKAN pagination/iteration, preserved `context.Canceled`/`DeadlineExceeded` across retries, added slow-response and mid-stream CSV cancellation tests, and fixed `parseRetryAfter` `time.Duration` overflow caught by fuzzing.
- **Dependencies:** None.
- **Acceptance criteria:** Regression tests pass under `go test -short -race ./...`.
- **Files:** `client/client.go`, `client/csv.go`, `client/retry.go`, `client/do_test.go`, `client/csv_test.go`, `endpoints/ckan.go`.

### 4. Structured Observability & Conditional HTTP Caching
- **Status:** `Merged` (PR [#34](https://github.com/AtaCanYmc/izmir-open-data-go/pull/34))
- **Priority:** P1
- **Rationale:** Added opt-in stdlib `log/slog` logging (`client.WithLogger`) and `ETag` / `If-None-Match` (`304 Not Modified`) caching via `client.NewETagTransport` without adding external dependencies.
- **Dependencies:** None.
- **Acceptance criteria:** Unit tests pass under `-race`; root `go.mod` stays stdlib-only.
- **Files:** `client/client.go`, `client/etag.go`, `client/observability_test.go`.

### 5. Live API Drift Monitoring
- **Status:** `Needs Verification` (workflow merged in PR [#32](https://github.com/AtaCanYmc/izmir-open-data-go/pull/32), awaiting first scheduled run verification)
- **Priority:** P1
- **Rationale:** Upstream İzmir Open Data endpoints occasionally change casing, paths, or status codes without notice.
- **Dependencies:** `.github/workflows/live-tests.yml`.
- **Acceptance criteria:** Weekly `live-tests.yml` workflow executes cleanly via `workflow_dispatch` and scheduled trigger; any upstream drift is triaged into tracked issues.
- **Files:** `.github/workflows/live-tests.yml`, `tests/live_test.go`.

---

## P1/P2 — API Parity

### 6. Verified ESHOT, İZSU, and Plaj Endpoints
- **Status:** `Merged` (PR [#30](https://github.com/AtaCanYmc/izmir-open-data-go/pull/30))
- **Priority:** P1
- **Rationale:** Added `Eshot.GetHatHareketSaatleri`, `Eshot.GetBaglantiTipleri` (JSON + CSV), `Izsu.GetTarifeListesi`, `Izsu.GetAboneSayilari`, `Izsu.GetSuKayiplari`, and `Plaj.GetMaviBayrakliPlajlarList`.
- **Dependencies:** `client.GetOpenDataBytes`.
- **Acceptance criteria:** Unit and contract tests pass for all added endpoints.
- **Files:** `endpoints/eshot.go`, `endpoints/izsu.go`, `endpoints/plaj.go`, `endpoints/p1_endpoints_test.go`.

### 7. Verified Model Fields & Typed CSV Models
- **Status:** `Merged` (PRs [#39](https://github.com/AtaCanYmc/izmir-open-data-go/pull/39), [#40](https://github.com/AtaCanYmc/izmir-open-data-go/pull/40), [#41](https://github.com/AtaCanYmc/izmir-open-data-go/pull/41))
- **Priority:** P2
- **Rationale:** Added verified live fields to `Eczane`, `IzsuTesis`, `CKANPackage`, and `CKANResource`, plus additive typed CSV methods `Vapur.GetDetayListTyped` and `Tramvay.GetPlanlananSeferSayilariTyped`.
- **Dependencies:** None.
- **Acceptance criteria:** Decoding tests pass; existing `GetDetayList` and `GetPlanlananiSeferSayilari` signatures preserved.
- **Files:** `endpoints/eczaneler.go`, `endpoints/izsu.go`, `endpoints/ckan.go`, `endpoints/vapur.go`, `endpoints/tramvay.go`.

### 8. Cross-SDK Contract Parity Audit (JS / Python)
- **Status:** `Needs Verification`
- **Priority:** P2
- **Rationale:** `specs/api-contract.v1.json` now covers all 35 Go service groups (39 contracts, PR [#38](https://github.com/AtaCanYmc/izmir-open-data-go/pull/38)), but cross-repo sync with the JS and Python SDKs has not yet been verified in CI.
- **Dependencies:** JS and Python SDK repositories.
- **Acceptance criteria:** Confirm `specs/api-contract.v1.json` schema and fixtures are identical across Go, JS, and Python repos or extracted to a shared spec source.
- **Files:** `specs/api-contract.v1.json`, `tests/contract_test.go`.

---

## P2 — SDK Quality

### 9. Contract Suite, Fuzzing, Benchmarks, and API Compatibility CI
- **Status:** `Merged` (PRs [#32](https://github.com/AtaCanYmc/izmir-open-data-go/pull/32), [#38](https://github.com/AtaCanYmc/izmir-open-data-go/pull/38))
- **Priority:** P2
- **Rationale:** Added `apidiff.yml`, CI coverage summary, `cmd/` CI validation, `well-document-gate.yml` SHA pinning, fuzz targets (`FuzzParseRetryAfter`, `FuzzStreamCSV`), and CSV/CKAN benchmarks.
- **Dependencies:** None.
- **Acceptance criteria:** `go test -short -race ./...`, benchmarks, and `apidiff.yml` pass on PRs.
- **Files:** `.github/workflows/ci.yml`, `.github/workflows/apidiff.yml`, `.github/workflows/well-document-gate.yml`, `client/fuzz_bench_test.go`, `endpoints/ckan_bench_test.go`.

### 10. Documentation & Governance Alignment
- **Status:** `Merged` (PRs [#31](https://github.com/AtaCanYmc/izmir-open-data-go/pull/31), [#36](https://github.com/AtaCanYmc/izmir-open-data-go/pull/36))
- **Priority:** P2
- **Rationale:** Added `README.en.md`, `cmd/README.md`, `docs/CLIENT.md`, `docs/CLI.md`, `docs/MCP.md`, package `doc.go` files, GitHub Issue/PR templates, `.editorconfig`, and `.gitattributes`.
- **Dependencies:** None.
- **Acceptance criteria:** `well-document-gate.yml` passes on documentation PRs.
- **Files:** `README.md`, `README.en.md`, `docs/`, `doc.go`, `client/doc.go`, `core/doc.go`, `endpoints/doc.go`, `.github/`.

---

## P3 — Ecosystem (Isolated `cmd/` Module)

### 11. `izmir` CLI & `izmir-mcp` Server
- **Status:** `Merged` (PRs [#31](https://github.com/AtaCanYmc/izmir-open-data-go/pull/31), [#36](https://github.com/AtaCanYmc/izmir-open-data-go/pull/36), [#37](https://github.com/AtaCanYmc/izmir-open-data-go/pull/37))
- **Priority:** P3
- **Rationale:** Built `izmir` CLI (`get`, `search`, `browse`, `inspect`, `datastore`, `stats`, `health`, `completion`; `table`, `json`, `ndjson`, `csv`, `markdown`, `geojson`; `--where`, `--select`) and read-only `izmir-mcp` server (STDIO + Streamable HTTP, domain tools, MCP Resources) in isolated `cmd/` module.
- **Dependencies:** Root SDK module.
- **Acceptance criteria:** `cd cmd && go test -race ./...` and both binary builds pass; root `go.mod` has no external dependencies.
- **Files:** `cmd/go.mod`, `cmd/izmir/`, `cmd/izmir-mcp/`, `cmd/internal/output/`.

### 12. Binary Distribution & Container Publishing (GoReleaser, Homebrew, GHCR)
- **Status:** `Needs Verification` (configs/workflows merged in PRs [#31](https://github.com/AtaCanYmc/izmir-open-data-go/pull/31), [#34](https://github.com/AtaCanYmc/izmir-open-data-go/pull/34), [#35](https://github.com/AtaCanYmc/izmir-open-data-go/pull/35), [#36](https://github.com/AtaCanYmc/izmir-open-data-go/pull/36); tag release not yet executed)
- **Priority:** P3
- **Rationale:** Automated cross-platform binaries, Homebrew formula, and multi-arch GHCR images for `izmir` and `izmir-mcp`.
- **Dependencies:** `v0.3.0` tag push and `HOMEBREW_TAP_GITHUB_TOKEN` repository secret.
- **Acceptance criteria:** First `v0.3.0` tag triggers `release.yml` and `packages.yml` cleanly; binaries and `ghcr.io/atacanymc/izmir-open-data-go:0.3.0` are installable.
- **Files:** `.goreleaser.yaml`, `Dockerfile`, `.github/workflows/release.yml`, `.github/workflows/packages.yml`.

### 13. CLI Integration Tests & ETag Cache Size Bounds
- **Status:** `Planned`
- **Priority:** P3
- **Rationale:** `cmd/izmir` currently has no dedicated command-level unit tests, and `client.ETagTransport` has an unbounded in-memory cache map.
- **Dependencies:** None.
- **Acceptance criteria:** Add `httptest`-backed tests for `cmd/izmir` commands and an optional max-entries cap on `client.ETagTransport`.
- **Files:** `cmd/izmir/`, `client/etag.go`.

---

## Release Milestones

- **`v0.2.0` (Released):** Verified P0 correctness fixes (`Vapur.GetHareketSaatleriByHat`, `Etkinlikler.GetEtkinlikById`), `v0.2.0` migration guide, CSV streaming, Open Data API transport, and CKAN support.
- **`v0.3.0` (Release PR [#27](https://github.com/AtaCanYmc/izmir-open-data-go/pull/27) Open):** Reliability hardening (JSON EOF limits, CKAN pagination, retry/CSV cancellation, `parseRetryAfter` overflow fix), new ESHOT/İZSU/Plaj endpoints, verified model fields, typed Vapur/Tramvay CSV models, `slog`/`ETag`/GeoJSON helpers, 35-service contract tests, and initial `cmd/` CLI + MCP + GoReleaser/GHCR distribution.
- **`v0.4.0` (Planned):** Cross-SDK `api-contract.v1.json` parity with JS/Python repos, `cmd/izmir` command test coverage, bounded `ETagTransport` cache, and verified live-test / release-pipeline automation.
