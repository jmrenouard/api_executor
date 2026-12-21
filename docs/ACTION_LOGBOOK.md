# API Executor — Action Logbook (`ACTION_LOGBOOK.md`)

This living governance register tracks all ongoing and completed engineering actions on the **API Executor (`go-admin-tool`)** repository.
In accordance with [`AGENTS.md`](../AGENTS.md) and [`.agents/rules/atomic-workflow.md`](../.agents/rules/atomic-workflow.md), every distinct item is tracked atomically (**1 Item = 1 Issue = 1 Branch = 1 Pull Request = 1 Merge**).

---

## 1. Ongoing Actions (`IN PROGRESS`)

_None._

---

## 2. Completed Actions (`COMPLETED`)

### `ACT-096` — Replace Apache `<If>` with `mod_setenvif` Directives in `.htaccess` for IONOS Compatibility (`Issue #192`)

- **Date**: 2026-12-21
- **GitHub Issue / Branch**: `#192` — `fix/issue-192-htaccess-setenvif-ionos`
- **Request**: Resolve HTTP `500 Internal Server Error` on IONOS caused by Apache `<If>` blocks in `.htaccess` by switching to `SetEnvIf Request_URI` + `env=` Header conditionals.
- **Changes**:
  - Modified [`scripts/build_versioned_docs.py`](../scripts/build_versioned_docs.py): Replaced `<If>` blocks in `render_htaccess` with `<IfModule mod_setenvif.c>` (`ROOT_REDIRECT`, `NOINDEX_DOC` with `!NOINDEX_DOC` exclusion for `latest_version`) and `env=` conditionals on `Header always set`.
  - Modified [`tests/test_mkdocs_publishing.py`](../tests/test_mkdocs_publishing.py), [`docs/RCA_REGISTER.md`](RCA_REGISTER.md), and [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Added `SetEnvIf` / `no-<If` assertions and documented `RCA-063`.
- **Result**:
  - Live IONOS probe confirmed `200 OK` on `/v2.1.0/` (no `X-Robots-Tag`), `302` + `Cache-Control: no-cache, no-store, must-revalidate` on `/`, and `X-Robots-Tag: noindex, follow` on `/v2.0.0/`, `/main/`, and `/dev/`.
  - `pytest tests/test_diataxis_documentation.py tests/test_mkdocs_publishing.py -q`: `25 passed`.

### `ACT-095` — Versioned Portal SEO, Root Sitemaps, `X-Robots-Tag`, and Cloudflare Beacon Persistence (`Issue #190`)

- **Date**: 2026-12-21
- **GitHub Issue / Branch**: `#190` — `fix/issue-190-seo-metadata-and-versioned-docs`
- **Request**: Implement SEO remediation for `https://api-executor.lightpath.fr/` (`robots.txt`, root `sitemap.xml`, `llms.txt`, `BingSiteAuth.xml`, `.htaccess` `X-Robots-Tag` and root `Cache-Control`, deduplicated homepage `<title>`, `og:*` / `twitter:card` / JSON-LD metadata, and source-level Cloudflare Web Analytics beacon persistence).
- **Changes**:
  - Created [`overrides/main.html`](../overrides/main.html): Overrode `htmltitle`, `extrahead`, and `scripts` blocks (with `page` null-safety for `404.html`) to deduplicate homepage `<title>`, emit OpenGraph, Twitter Card, Schema.org JSON-LD (`SoftwareApplication` / `TechArticle`), and inject the Cloudflare Web Analytics beacon.
  - Modified [`mkdocs.yml`](../mkdocs.yml), [`scripts/mkdocs_hooks.py`](../scripts/mkdocs_hooks.py), and [`scripts/build_versioned_docs.py`](../scripts/build_versioned_docs.py): Wired `custom_dir: overrides`, `DEFAULT_CF_BEACON_TOKEN` with `CF_BEACON_TOKEN` override, `ALWAYS_OVERLAY_FILES` overlay for `overrides/main.html`, root `robots.txt` / `sitemap.xml` / `llms.txt` / `BingSiteAuth.xml` generation, root `Cache-Control: no-cache, no-store, must-revalidate`, and `X-Robots-Tag: noindex, follow` on `main/`, `dev/`, `master/`, and superseded releases.
  - Modified [`.github/workflows/docs-publish.yml`](../.github/workflows/docs-publish.yml), [`.github/workflows/docs-ci.yml`](../.github/workflows/docs-ci.yml), [`tests/test_mkdocs_publishing.py`](../tests/test_mkdocs_publishing.py), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Added `overrides/**` path triggers, SEO artifact smoke checks, unit/E2E SEO assertions, and `RCA-062`.
- **Result**:
  - `pytest tests/test_diataxis_documentation.py tests/test_mkdocs_publishing.py -v`: `25 passed` (`exit 0`).
  - `go test -v ./docs/...`: `10 passed` (`exit 0`).

### `ACT-094` — Deterministic Subprocess Readiness & Scoped Windows Orphan Verification in `internal/jobs` (`Issue #188`)

- **Date**: 2026-12-07
- **GitHub Issue / Branch**: `#188` — `fix/issue-188-jobs-readiness-scoped-orphans`
- **Request**: Eliminate blind startup sleeps and global `tasklist`/`taskkill` `PING.EXE` cross-process interference in `TestChallenger_Cancellation_RunningSubprocessTree_LatencyAndOrphans` and `TestChallenger_Cancellation_RunningJobViaEngine` while keeping all cancellation thresholds (`500ms` Unix / `800ms` Windows) unchanged.
- **Changes**:
  - Created [`internal/jobs/m1_stress_challenge_test_windows.go`](../internal/jobs/m1_stress_challenge_test_windows.go) (`//go:build windows`): Implemented `childProcessSnapshot` and `snapshotDescendantProcesses` using `CreateToolhelp32Snapshot` BFS over `ParentProcessID` from `os.Getpid()`, pre-cancel `OpenProcess` handle capture, and `GetExitCodeProcess` polling (`WaitExitedAndVerify`) scoped strictly to captured descendants.
  - Created [`internal/jobs/m1_stress_challenge_test_unix.go`](../internal/jobs/m1_stress_challenge_test_unix.go) (`//go:build !windows`): Implemented no-op `childProcessSnapshot` stubs for clean Linux/macOS CI builds.
  - Modified [`internal/jobs/m1_stress_challenge_test.go`](../internal/jobs/m1_stress_challenge_test.go): Added thread-safe `readyMarkerWriter`, switched `TestChallenger_Cancellation_RunningSubprocessTree_LatencyAndOrphans` to `"127.0.0.1"` / `"READY"` readiness synchronization (`5s` timeout) and scoped `PING.EXE` snapshot checks (`snap.Count() > 0`, `WaitExitedAndVerify`), and switched `TestChallenger_Cancellation_RunningJobViaEngine` to `"READY"` stdout synchronization (`12s` safety timeout).
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) and [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `RCA-061` and `ACT-094`.
- **Result**:
  - `go vet ./internal/jobs/...`: passed (`exit 0`).
  - `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c -o NUL ./internal/jobs`: passed (`exit 0`, zero untracked binaries).
  - `go test -v -count=1 -cover -run "TestChallenger_Cancellation_" ./internal/jobs/...`: `4 passed` (`3.5478ms` and `20.9955ms` cancellation latencies, `45.3%` targeted coverage, `3.663s`, `exit 0`).
  - `go test -count=1 -cover ./internal/jobs/...`: `50 passed`, `83.9%` statement coverage (`4.983s`, `exit 0`).

### `ACT-093` — Eliminate Windows Process-Tree Cancellation Latency via Kernel Job Objects (`Issue #186`)

- **Date**: 2026-12-07
- **GitHub Issue / Branch**: `#186` — `fix/issue-186-windows-job-object-cancel-latency`
- **Request**: Eliminate Windows parallel cancellation latency (`> 800ms` SLA breaches caused by synchronous `taskkill.exe` spawning) via Windows kernel Job Objects while preserving all SLAs (`500ms` Unix / `800ms` Windows) and public signatures.
- **Changes**:
  - Modified [`go.mod`](../go.mod): Promoted `golang.org/x/sys` to a direct dependency for `golang.org/x/sys/windows`.
  - Modified [`internal/core/executor_windows.go`](../internal/core/executor_windows.go) and [`internal/core/executor_unix.go`](../internal/core/executor_unix.go): Implemented `RunCommandWithProcessGroup(cmd *exec.Cmd) error` using Windows Job Objects (`CreateJobObject`, `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, `AssignProcessToJobObject`, synchronous `TerminateJobObject` in `cmd.Cancel`, and `taskkill.exe` fallback).
  - Modified [`internal/core/executor.go`](../internal/core/executor.go) and [`internal/gatekeeper/cli_client.go`](../internal/gatekeeper/cli_client.go): Routed subprocess execution through `RunCommandWithProcessGroup(cmd)` / `core.RunCommandWithProcessGroup(cmd)`.
  - Modified [`internal/core/executor_test.go`](../internal/core/executor_test.go): Added `TestRunCommandWithProcessGroup_NilAndTreeCancellation` and `TestConfigureCommandProcessGroupAndSandbox_DirectCmdRunFallback`.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) and [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `RCA-060` and `ACT-093`.
- **Result**:
  - `go mod verify`, `go vet ./...`, and `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go vet ./...`: passed (`exit 0`).
  - `internal/core` (`82.2%` coverage) and `internal/gatekeeper` (`77.0%` coverage): passed (`exit 0`).
  - `go test -count=1 ./...` (`5/5` parallel runs) and `go test -count=1 -p 1 -cover ./...`: `953 passed in 14 packages` (`exit 0`).
  - `go test -v ./tests/e2e/...` (`104 passed`) and `go test -count=1 ./docs/...` (`ok`): passed (`exit 0`).

### `ACT-092` — Eliminate Windows PowerShell CLR Startup Contention in `TestCallTimeoutDefaultAndPerCallOverride` (`Issue #184`)

- **Date**: 2026-12-07
- **GitHub Issue / Branch**: `#184` — `fix/issue-184-windows-timeout-override-test-contention`
- **Request**: Eliminate pre-existing Windows timing-contention flakiness in `TestCallTimeoutDefaultAndPerCallOverride` (`action-short-default` `2s` per-call override) caused by `powershell.exe` CLR startup latency under sequential and parallel `go test` runs, while keeping all timeout durations, payloads, and assertions unchanged.
- **Changes**:
  - Modified [`internal/api/metrics_timeout_test.go`](../internal/api/metrics_timeout_test.go): Added `timeoutHelperArg` (`"metrics-timeout-helper-sleep-250ms"`) and `TestMetricsTimeoutSubprocessHelper` (returns immediately during normal `go test` runs; sleeps `250ms`, prints `"done\n"`, and exits `0` when invoked with `timeoutHelperArg`), and updated `setupTestEnvForMetricsAndTimeout` on `runtime.GOOS == "windows"` so `action-short-default` invokes `os.Executable()` (with `os.Args[0]` fallback) with `Args: []string{"-test.run=^TestMetricsTimeoutSubprocessHelper$", "--", timeoutHelperArg}` and `Timeout: "50ms"`, keeping `action-slow` (`powershell`) and all test assertions unchanged.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Recorded `RCA-059` documenting the PowerShell CLR startup contention root cause and subprocess helper fix.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-092` (PR and merge references to be finalized at PR creation/merge).
- **Result**:
  - `go vet ./internal/api/...`: passed (`exit 0`).
  - `go test -count=1 ./internal/api/...` (`5` consecutive runs): passed (`529 passed` across `5/5` runs, `exit 0`).
  - `go test -v -count=1 -cover -run "TestCallTimeoutDefaultAndPerCallOverride|TestMetricsTimeoutSubprocessHelper" ./internal/api/...`: passed (`TestMetricsTimeoutSubprocessHelper` `0.00s`, `TestCallTimeoutDefaultAndPerCallOverride` `1.88s`, `exit 0`).
  - `go test -count=1 -cover ./internal/api/...`: passed (`529 passed`, `85.9%` statement coverage, `10.121s`, `exit 0`).

### `ACT-091` — Link `CGO_ENABLED=0` Fallback Sites (`APP-001`, `APP-005`) & Resolve Stale `APP-XXX` Register Entries (`Issue #182`)

- **Date**: 2026-12-07
- **GitHub Issue / Branch**: `#182` — `chore/issue-182-rca-register-fallback-refs`
- **Request**: Link the `CGO_ENABLED=0` in-memory fallback sites in `internal/database/db.go` (`APP-001`) and `internal/plugins/db_exposure.go` (`APP-005`) to their register entries, and resolve stale or trigger-less `APP-XXX` entries (`APP-008`, `APP-019`, `APP-016`, `APP-012`) in `docs/RCA_REGISTER.md`.
- **Changes**:
  - Modified [`internal/database/db.go`](../internal/database/db.go) (M1): Added English `APP-001` reference markers at the `CGO_ENABLED=0` in-memory fallback trigger in `NewDB` (`L104`) and the `IsInMemory` doc comment (`L119`).
  - Modified [`internal/plugins/db_exposure.go`](../internal/plugins/db_exposure.go) (M1): Added an English `APP-005` reference marker at the `execQueryReadOnly` simulated `SELECT` projection in `CGO_ENABLED=0` in-memory fallback mode (`L358`).
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (M2): Closed/archived `APP-008` inline citing `307` live plugins (`282` YAML + `24` native + `ops-quick-tools`) and the `existingCount >= 300` short-circuit in `tests/e2e/setup_test.go`; replaced the `cosign verify` command in `APP-019` and the upstream proxy workaround in `APP-016` with concrete removal triggers (`IDEA-013` / KMS signing and per-profile `http.Server` / `CertManager` binding aligned with `IDEA-018`); updated `APP-012` with the verified documentation state (`chown -R 10001:10001` present in `docs/02-how-to-guides/deployment/deploy-rootless-docker-and-tls.md` and `docker/DOCKERHUB_OVERVIEW.md`, while named Docker volumes and `README.md` `chown` guidance remain omitted) and concrete removal triggers.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded and finalized `ACT-091`.
- **Result**:
  - `go vet ./...`: passed (`exit 0`).
  - `go test -count=1 -p 1 ./...`: passed (`950 passed in 14 packages`, `exit 0`; isolated `internal/jobs` and `internal/api` reruns also passed 100%, eliminating parallel Windows CPU timing contention).
  - `go test -count=1 ./docs/...`: passed (`10 passed in 1 package`, `exit 0`).
  - `pytest tests/test_diataxis_documentation.py -k "links or math" -v`: `2 passed` (`0` broken relative links, `0` LaTeX math violations).

### `ACT-090` — Comprehensive Docker Hub Repository Overview & Automated Sync Workflow (`Issue #180`)

- **Date**: 2026-12-01
- **GitHub Issue / Branch**: `#180` — `docs/issue-180-dockerhub-overview`
- **Request**: Author a complete Docker Hub overview for `https://hub.docker.com/r/jmrenouard/api_executor` and automate synchronization in CI/CD.
- **Changes**:
  - Created [`docker/DOCKERHUB_OVERVIEW.md`](../docker/DOCKERHUB_OVERVIEW.md): Comprehensive English overview strictly under Docker Hub's `25,000`-byte `full_description` cap using absolute links only, documenting Zero-Trust command execution, HTTPS/TLS 1.3 default, `307` plugins across 10 domains, HITL + `MicroLLM` (`microllm.guard.v1`) + `CISBenchmarks` (`cis.mcp.contract.v1`), SHA-256 audit + MCP replay, async priority jobs + SSE streaming, `/health`/`/readyz` probes, OTLP push/pull, 10-tab Web Console, multi-arch tags (`linux/amd64`, `linux/arm64`), rootless `10001:10001` Compose deployment, Cosign verification, and Diataxis portal links.
  - Modified [`.github/workflows/docker-publish.yml`](../.github/workflows/docker-publish.yml): Added `overview_only` `workflow_dispatch` input and least-privilege `docker-hub-overview` job syncing `docker/DOCKERHUB_OVERVIEW.md` to `https://hub.docker.com/v2/repositories/jmrenouard/api_executor/` via Python stdlib.
  - Modified [`docs/branding_test.go`](branding_test.go): Added `TestDockerHubOverviewCompletenessAndLimits` asserting byte bounds, zero relative links/Mermaid fences, required sections, and workflow markers.
- **Result**:
  - Verified YAML syntax (`yaml.safe_load`), `go vet ./...`, `go test -count=1 -p 1 -cover ./docs/...` (`100.0%`), `go test -count=1 ./...` (`950 passed in 14 packages`), and `pytest tests/ -v` (`25 passed in 23.33s`).

### `ACT-089` — Diataxis Documentation & Reference Sync for Health Probes, OTLP Pusher, SSE Stream, Jobs Config, and HITL Web UI (`Issue #178`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: `#178` — `docs/issue-178-diataxis-sync-new-features`
- **Request**: Synchronize Diátaxis reference specs, ASD-STE100 Issue 9 how-to guides, tutorials, `README.md`, `SECURITY.md`, and `docs/index.md` with the five recently merged features (`ACT-084` through `ACT-088`: outbound OTLP pusher, `/health`/`/healthz`/`/readyz` probes and Docker `HEALTHCHECK`, configurable `jobs:` engine, `/api/v1/jobs/{id}/stream` SSE stream, and 10-tab Web Admin Console with Tab 10 HITL Approvals, Tab 6 MCP verify/replay, live `/api/v1/version`, and Tab 9 SSE).
- **Changes**:
  - Modified [`docs/03-reference/api-and-cli/rest-mcp-endpoints-and-env.md`](03-reference/api-and-cli/rest-mcp-endpoints-and-env.md): Added `GET /health`, `GET /healthz`, `GET /readyz`, and `GET /api/v1/jobs/{id}/stream`, updated route/mux counts to `53` HTTP/REST routes across `49` static `mux.Handle` mounts, fixed `GET/POST /api/v1/mcp` description, and clarified `db-exposure` single-DB scope (`database.path`).
  - Modified [`docs/03-reference/configuration/config-schema-and-profiles.md`](03-reference/configuration/config-schema-and-profiles.md) and [`docs/03-reference/index.md`](03-reference/index.md): Added top-level `jobs:` schema table (`workers_count`, `queue_capacity`, `max_log_bytes`, `prune_interval`, `max_job_age`, `max_retained_jobs`), documented active outbound `OTLPPusher` behavior under `otlp_export`, and clarified `plugins.allowed_db_paths` as reserved in single-DB mode.
  - Modified [`docs/03-reference/troubleshooting-codes/error-and-alert-matrix.md`](03-reference/troubleshooting-codes/error-and-alert-matrix.md): Added `503 Service Unavailable` readiness status row and alert matrix rows for degraded `GET /readyz` and OTLP outbound push failures.
  - Modified [`docs/02-how-to-guides/deployment/deploy-rootless-docker-and-tls.md`](02-how-to-guides/deployment/deploy-rootless-docker-and-tls.md) and [`docs/02-how-to-guides/operations/manage-async-jobs-and-presets.md`](02-how-to-guides/operations/manage-async-jobs-and-presets.md): Added ASD-STE100 Issue 9 steps for `otlp_export` push config, `/health` & `/readyz` checks, `jobs:` tuning, and `GET /api/v1/jobs/{id}/stream` SSE streaming.
  - Modified [`README.md`](../README.md), [`SECURITY.md`](../SECURITY.md), [`docs/index.md`](index.md), [`docs/01-tutorials/index.md`](01-tutorials/index.md), and [`docs/01-tutorials/02-plugins-and-mcp-sandbox.md`](01-tutorials/02-plugins-and-mcp-sandbox.md): Updated route/mux counts (`53`/`49`, `35` logical groups), 10-tab Web Admin Console summary, Docker `HEALTHCHECK` (`/health`), and RBAC matrix.
  - Verified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) marks `IDEA-008` implemented (`ACT-087` / Issue `#171`).
- **Result**:
  - `diataxis_check.py docs --strict --check-ste --lang en`: `0` errors, `0` warnings across `27` markdown files.
  - `ste_check.py --mode procedural --lang en` on `docs/02-how-to-guides/`: `0` errors, `0` warnings.
  - `pytest tests/ -v`: `25 passed`.
  - `go test -count=1 ./docs/...` and `go test -count=1 ./tests/e2e/...`: all tests passed.

### `ACT-088` — Web Admin Console Zero-Trust Bastion UI (Tab 10 HITL Approvals, Tab 6 MCP Verify/Replay, Live Version Badge, Tab 9 SSE Stream) (`Issue #172`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: `#172` — `feat/issue-172-webui-hitl-mcp-replay-version`
- **Request**: Enhance `web/static/index.html` with live `/api/v1/version` header badge, Tab 6 MCP trace chain/per-trace SHA-256 verification and dry-run/live replay controls, Tab 9 `fetch()`-based SSE log streaming with `/logs?offset=` polling fallback, and Tab 10 (`10. HITL Approvals`) management UI; add `TestWebAdministrationConsole_Tab10_HITLApprovalsAndMCPReplay` in `internal/api/web_console_test.go`.
- **Changes**:
  - Modified [`web/static/index.html`](../web/static/index.html):
    - Replaced static `v2.0 Enterprise` header badge with `#app-version-badge` populated via `loadVersion()` (`GET /api/v1/version`, defaulting to `v2.2.0`).
    - Added Tab 6 (`mcp`) `Verify Trace Chain` (`GET /api/v1/mcp/traces/verify`) with `VALID`/`TAMPERED` badges, per-trace `Verify` (`GET /api/v1/mcp/traces/{id}/verify`), and `Replay (Dry-Run)` / `Replay (Live)` (`POST /api/v1/mcp/traces/{id}/replay`) with `try...catch` and `statusBanner` feedback.
    - Added Tab 9 (`jobs`) live log modal `streamJobLogsSSE()` using `fetch()` with `this.headers()` + `response.body.getReader()` against `GET /api/v1/jobs/{id}/stream` and clean fallback to `/logs?offset=` polling.
    - Added Tab 10 (`id: 'approvals'`, `10. HITL Approvals`, `data-tab="approvals"`, `id="tab-approvals"`) with status filters (`all`, `pending`, `approved`, `rejected`, `consumed`, `expired`), approval metadata display (`id`, `status`, `channel:action`, `requester_id`, `payload_sha256`, `gatekeeper_decision`, `risk_score`, `expires_at`), decision comment input, and `Approve` / `Reject` actions (`POST /api/v1/approvals/{id}/approve`, `/reject`), wired `loadVersion()` and `loadApprovals()` into `refreshAll()` `Promise.allSettled([...])`.
  - Modified [`internal/api/web_console_test.go`](../internal/api/web_console_test.go): Added `TestWebAdministrationConsole_Tab10_HITLApprovalsAndMCPReplay` covering HTML/JS markers and live HTTP roundtrips for `/api/v1/version`, `/api/v1/approvals*`, and `/api/v1/mcp/traces*`.
- **Result**:
  - `node --check` on extracted `<script>` block: passed (`0` syntax errors).
  - `go vet ./...`, `go test -count=1 -p 1 -cover ./...`, and `go test -count=1 ./tests/e2e/...` (post-merge with `origin/main`): all `14` Go packages passed.

### `ACT-087` — Server-Sent Events (SSE) Job Log & Status Stream (`Issue #171`, `IDEA-008`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: `#171` — `feat/issue-171-sse-job-log-stream`
- **Request**: Implement `GET /api/v1/jobs/{id}/stream` (SSE live push streaming for job logs and status transitions with `Last-Event-ID` / `?offset=` resume, `WriteTimeout` deadline clearing, RBAC, and bounded Prometheus route normalization) and expose `stream_url` in `SubmitJobResponse`.
- **Changes**:
  - Created [`internal/api/job_stream.go`](../internal/api/job_stream.go): Implemented `StreamJobLogsHandler` enforcing `JobEngine != nil` (`503`), `jobs:read` RBAC + audit denial (`401`/`403`), `GetJob` (`404`), `?offset=` and `Last-Event-ID` resume, `http.Flusher` verification (`500`), per-connection `http.NewResponseController(w).SetWriteDeadline(time.Time{})` deadline clearing, SSE headers (`text/event-stream`, `no-cache`, `keep-alive`, `X-Accel-Buffering: no`), `100ms` poll + `15s` `: keepalive` heartbeat + `r.Context().Done()` cancellation, emitting `status`, `log`, and terminal `done` (`eof: true`) events.
  - Modified [`internal/api/job_handlers.go`](../internal/api/job_handlers.go): Dispatched `case "stream":` (`GET` only, `405` + `Allow: GET` otherwise) in `JobSubroutesHandler` and added `StreamURL` (`stream_url`) to `SubmitJobResponse`.
  - Modified [`internal/api/router.go`](../internal/api/router.go) and [`internal/api/security_middleware.go`](../internal/api/security_middleware.go): Normalized `/api/v1/jobs/:id/stream` in `normalizeMetricPath` and added `Unwrap() http.ResponseWriter` to `responseWriter` and `maxBytesResponseWriter` for `http.ResponseController` and `http.Flusher` propagation.
  - Created [`internal/api/job_stream_test.go`](../internal/api/job_stream_test.go) and updated [`internal/api/router_test.go`](../internal/api/router_test.go): Verified live SSE `status`/`log`/`done` streaming, incremental running updates, `?offset=` and `Last-Event-ID` resume, `401`/`403`/`404`/`405`/`500`/`503` enforcement, client cancel without goroutine leaks, `WriteTimeout` clearing with keepalives, and Prometheus route normalization.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (`ACT-087`) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (marked `IDEA-008` implemented).
- **Result**:
  - Verified `go vet ./...`, `go test -count=1 -p 1 -cover ./...`, and `go test -count=1 ./tests/e2e/...` pass 100% across all 14 Go packages.

### `ACT-086` — Configurable Async Job Engine via `config.yaml` (`Issue #168`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: `#168` — `feat/issue-168-configurable-job-engine`
- **Request**: Make the asynchronous job engine (`workers_count`, `queue_capacity`, `max_log_bytes`, `prune_interval`, `max_job_age`, `max_retained_jobs`) configurable via `config.yaml`, expose sanitized job engine configuration in `GET /api/v1/config`, wire effective values in `cmd/server/main.go`, and cover with unit tests.
- **Changes**:
  - Modified [`internal/core/config.go`](../internal/core/config.go): Added `JobsConfig`, `DefaultJobsConfig()`, safe effective getters (`EffectiveWorkersCount` default `4`, `EffectiveQueueCapacity` default `1000`, `EffectiveMaxLogBytes` default `2<<20`, `EffectivePruneInterval` default `10m`, `EffectiveMaxJobAge` default `168h`, `EffectiveMaxRetainedJobs` default `10000`), `SanitizedJobsConfig`, `JobsConfig.Sanitized()`, `Config.Jobs`, and `SanitizedConfigView.Jobs` populated in `DefaultConfig()` and `MultiConfigManager.SanitizedView`.
  - Modified [`internal/api/config_handlers.go`](../internal/api/config_handlers.go): Included `Jobs: cfg.Jobs.Sanitized()` in `buildFallbackSanitizedView`.
  - Modified [`cmd/server/main.go`](../cmd/server/main.go): Replaced `jobs.DefaultEngineConfig()` with `jobs.EngineConfig` populated from `config.Jobs.Effective*()`.
  - Modified [`config.yaml`](../config.yaml): Added default `jobs:` configuration block while preserving all version and rootless UID/GID `10001` sandbox markers.
  - Modified [`internal/core/config_test.go`](../internal/core/config_test.go), [`internal/api/config_handlers_test.go`](../internal/api/config_handlers_test.go), and [`cmd/server/main_test.go`](../cmd/server/main_test.go): Added unit tests for YAML parsing, default fallbacks, invalid duration fallbacks, `GET /api/v1/config` multi-config and fallback views, and `initializeServerEnv` applying custom `jobs` limits.
- **Result**:
  - `go vet ./...`: passed (`exit 0`).
  - `go test -count=1 -p 1 -cover ./...`: all `14` Go packages passed (`cmd/server` `86.0%`, `docs` `100.0%`, `internal/api` `85.6%`, `internal/approval` `60.4%`, `internal/audit` `94.2%`, `internal/auth` `92.0%`, `internal/core` `82.7%`, `internal/database` `94.6%`, `internal/gatekeeper` `77.0%`, `internal/jobs` `85.5%`, `internal/mcp` `80.1%`, `internal/plugins` `83.3%`, `internal/version` `90.6%`, `tests/e2e` `9.445s`).
  - `go test -count=1 ./tests/e2e/...`: passed (`10.800s`).

### `ACT-085` — Dedicated Health & Readiness Probe Endpoints (`/health`, `/healthz`, `/readyz`) (`Issue #170`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: `#170` — `feat/issue-170-health-readiness-probes`
- **Request**: Implement dedicated unauthenticated liveness (`/health`, `/healthz`) and subsystem readiness (`/readyz`) probe endpoints, mount them in `internal/api/router.go`, update `Dockerfile` `HEALTHCHECK` from `/metrics` to `/health`, add unit and router metric normalization tests, and record `RCA-058` in `docs/RCA_REGISTER.md`.
- **Changes**:
  - Created [`internal/api/health_handlers.go`](../internal/api/health_handlers.go): Implemented `HealthHandler` (`GET /health`, `GET /healthz`) returning `200 OK` JSON (`status`, `uptime_seconds`, `version`, `tls_enabled`) without exposing secrets or file paths, and `ReadinessHandler` (`GET /readyz`) checking active subsystems (`database`, `tls`, `jobs`) and returning `200 OK` (`ready`) or `503 Service Unavailable` (`not_ready`), both enforcing `405 Method Not Allowed` with `Allow: GET`.
  - Modified [`internal/api/router.go`](../internal/api/router.go): Mounted `/health`, `/healthz`, and `/readyz` on `mux` and added `"/healthz"` and `"/readyz"` to `knownStaticPaths` and `registeredVersionPaths`.
  - Modified [`Dockerfile`](../Dockerfile): Updated `HEALTHCHECK` URL from `https://127.0.0.1:8080/metrics` to `https://127.0.0.1:8080/health` while preserving `wget --no-check-certificate -qO-` and UID `10001` hardening.
  - Created [`internal/api/health_handlers_test.go`](../internal/api/health_handlers_test.go) and updated [`internal/api/router_test.go`](../internal/api/router_test.go): Added coverage for liveness/readiness `200 OK`, `405` + `Allow: GET`, `503` degraded readiness (closed SQL DB, expired TLS cert, and full job queue), public access with `RequireAuth: true`, secret/path redaction, and `normalizeMetricPath`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (`ACT-085`) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (`RCA-058`).
- **Result**:
  - `go vet ./...`: passed (`exit 0`).
  - `go test -count=1 -p 1 -cover ./...`: all 14 packages passed (`cmd/server` `85.0%`, `docs` `100.0%`, `internal/api` `85.7%`, `internal/approval` `60.4%`, `internal/audit` `94.2%`, `internal/auth` `92.0%`, `internal/core` `82.0%`, `internal/database` `94.6%`, `internal/gatekeeper` `77.0%`, `internal/jobs` `85.5%`, `internal/mcp` `80.1%`, `internal/plugins` `83.3%`, `internal/version` `90.6%`, `tests/e2e` `12.702s`).
  - `go test -count=1 ./tests/e2e/...`: passed (`12.345s`).
  - Pending `/ponytail-review` and PR merge.

### `ACT-084` — Outbound OTLP/HTTP Background Metrics Pusher (`Issue #169`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: `#169` — `feat/issue-169-otlp-background-pusher`
- **Request**: Implement the outbound OTLP/HTTP background metrics pusher (`OTLPPusher`) in `internal/api/metrics_otlp.go`, wire startup and graceful shutdown in `cmd/server/main.go`, preserve `GET /api/v1/metrics/otlp` `OTLPExportMetricsRequest` JSON compatibility, add unit and lifecycle tests, and record `RCA-057`.
- **Changes**:
  - Modified [`internal/api/metrics_otlp.go`](../internal/api/metrics_otlp.go): Added `OTLPPusher` and `OTLPPusherStats` (`NewOTLPPusher`, `Start`, `PushOnce`, `Close`, `Stats`) with strict `http`/`https` non-empty-host endpoint validation (returning `nil, nil` when disabled or empty), reusable `http.Client` with `EffectiveTimeout()`, TLS `MinVersion: tls.VersionTLS12` + `InsecureSkipVerify`, `CheckRedirect` blocking non-http(s) redirects, custom `Headers` + `Content-Type: application/json`, 4 KiB bounded response draining for keep-alive reuse, ticker loop on `EffectivePushInterval()`, and idempotent `Close()`.
  - Modified [`cmd/server/main.go`](../cmd/server/main.go): Initialized and started `otlpPusher` in `initializeServerEnv` when `config.OTLPExport.Enabled && strings.TrimSpace(config.OTLPExport.Endpoint) != ""`, and stopped it in `cleanup()`.
  - Modified [`internal/api/metrics_otlp_test.go`](../internal/api/metrics_otlp_test.go) and [`cmd/server/main_test.go`](../cmd/server/main_test.go): Added `TestNewOTLPPusher_NoOpAndValidation`, `TestOTLPPusher_PushOnce_SuccessAndHeaders`, `TestOTLPPusher_PushOnce_ErrorStatusRedirectAndTLS`, `TestOTLPPusher_BackgroundTickerAndCleanClose`, and `TestInitializeServerEnv_OTLPPusherLifecycleAndValidation`.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Recorded `ACT-084` and `RCA-057`.
- **Result**:
  - `go vet ./...`, `go test -count=1 -p 1 -cover ./...` (`14` Go packages: `cmd/server` `85.9%`, `internal/api` `85.4%`), and `go test -count=1 ./tests/e2e/...` (`7.232s`) all passed 100%.

### `ACT-083` — Executable Go E2E Verification Suite for Tutorials & How-To Runbooks (`Issue #166`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: [`#166`](https://github.com/jmrenouard/api_executor/issues/166) / [`PR #167`](https://github.com/jmrenouard/api_executor/pull/167) — `test/issue-166-tutorial-howto-exec`
- **Request**: Add executable Go E2E tests in `tests/e2e/` that extract and validate YAML configurations from `docs/01-tutorials/` and `docs/02-how-to-guides/`, compile and start `./cmd/server` (`go-admin-tool`) over real HTTPS TLS 1.3 (`CONFIG_PATH`), and execute end-to-end tutorial and how-to API workflows (`version`, `auth/login`, `auth/tokens`, `execute`, `/metrics`, `plugins`, `db/query`, `mcp`, `MicroLLM` `x_abstain` + distinct-admin HITL approvals, `jobs` logs/queue, `presets/activate`, `tls/renew`, and `service-accounts/rotate`).
- **Changes**: Added `tests/e2e/tutorial_howto_exec_test.go` (`TestTutorialsAndHowTos_ExecutableSuite`) implementing five cross-platform (Linux/WSL + Windows) live verification subtests compiling `./cmd/server` and exercising documented configs and HTTPS TLS 1.3 flows: `HowTo_DeployRootlessConfigParsesAndValidates`, `Tutorial1_LocalHTTPSQuickstart`, `Tutorial2_PluginsAndMCPSandbox`, `Tutorial3AndHowTos_BastionAsyncPresetsAndKeyRotation`, and `TutorialCleanupAndShellBlockSanity`.
- **Result**: `gofmt -l`, `go vet ./...`, all `13` Go unit/coverage packages (`cmd/server` `84.4%`, `internal/api` `85.5%`, `docs` `100.0%`, etc.), full WSL `go test -count=1 ./tests/e2e/...` (`139.611s`), Windows native `TestTutorialsAndHowTos_ExecutableSuite` (`3.625s`, 5/5), `pytest tests -v` (`25 passed`), `diataxis_check.py --strict --check-ste --lang en` (`0` errors across `27` files), and `audit_helpers.py` (`34` files, `6/6` `mmdc`, `0` errors) all passed; pending PR #167 merge targeting `main`.

### `ACT-082` — Mermaid Standardization, ASD-STE100 Compliance, Factual Doc Alignment & Validation Gates (`Issue #164`)

- **Date**: 2026-11-24
- **GitHub Issue / Branch**: [`#164`](https://github.com/jmrenouard/api_executor/issues/164) — `docs/issue-164-mermaid-ste-facts-gates`
- **Request**: Convert remaining ASCII box-arrow diagrams to valid Mermaid flowcharts, remediate the `docs/02-how-to-guides/index.md` ASD-STE100 Rule 5.1 sentence length error, align factual discrepancies across `SECURITY.md`, `README.md`, `docs/index.md`, tutorials, how-to guides, and reference docs against Go source and releases, and enforce Mermaid/ASCII/i18n/STE gates in `tests/test_diataxis_documentation.py` and `tests/test_mkdocs_publishing.py`.
- **Changes**:
  - Replaced all `4` ASCII/Unicode box-arrow diagrams with column-0 `mermaid` flowcharts in [`docs/SECURITY_AND_ARCHITECTURE_ANALYSIS.md`](SECURITY_AND_ARCHITECTURE_ANALYSIS.md), [`docs/releases/v2.1.0.md`](releases/v2.1.0.md), [`docs/articles/2026-11-08-optimizing-api-executor-for-scale-and-mcp-workloads.en.md`](articles/2026-11-08-optimizing-api-executor-for-scale-and-mcp-workloads.en.md), and [`docs/articles/2026-11-08-optimisation-api-executor-haute-performance-mcp.fr.md`](articles/2026-11-08-optimisation-api-executor-haute-performance-mcp.fr.md).
  - Rewrote [`docs/02-how-to-guides/index.md`](02-how-to-guides/index.md) intro prose into short ASD-STE100 compliant sentences and fixed the semicolon violation in [`docs/02-how-to-guides/deployment/deploy-rootless-docker-and-tls.md`](02-how-to-guides/deployment/deploy-rootless-docker-and-tls.md) (`v2.1.0` container release note).
  - Reconciled `SECURITY.md` against `internal/api/router.go`, `internal/auth/manager.go`, `internal/core/executor.go`, and `cmd/server/main.go` (`49` documented routes across `46` mux mounts, `1 MiB` sync output cap on `L63` & `L126`, `Session login, PAT lifecycle` on `L162`, `5s/15s/30s/60s` timeouts, `"unknown"` overflow label); reconciled endpoint counts across `docs/index.md`, `docs/01-tutorials/index.md`, `docs/01-tutorials/02-plugins-and-mcp-sandbox.md`, and `docs/03-reference/api-and-cli/rest-mcp-endpoints-and-env.md` (`49` routes / `CONFIG_PATH`-only note); aligned `README.md` plugin totals (`307`), native IDs from `internal/plugins/builtin.go`, and `v2.1.0` release image/archive examples; removed 4 French parenthetical comment phrases from `internal/core/executor.go` (`L226`, `L239`) and `internal/core/executor_test.go` (`L291`, `L304`).
  - Extended [`tests/test_diataxis_documentation.py`](../tests/test_diataxis_documentation.py) (`test_howto_guides_asd_ste100_structural_compliance` covering `index.md`, and `test_markdown_no_ascii_diagrams_and_valid_mermaid`) and [`tests/test_mkdocs_publishing.py`](../tests/test_mkdocs_publishing.py) (`test_mkdocs_english_only_nav_and_fr_exclusion` plus built `lang="en"` and zero FR page assertions), and logged `RCA-056` in [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - `diataxis_check.py docs --strict --check-ste --lang en`: passed (`0 error(s), 0 warning(s) across 27 markdown file(s)`).
  - `ste_check.py --mode procedural --lang en` (all `6` files under `docs/02-how-to-guides/`, including `index.md`): passed (`0 errors, 0 warnings`).
  - `audit_helpers.py` + Playwright Chromium crawl across `site_dist/main`: passed (`34` files scanned, `6` Mermaid blocks, `mmdc` `6/6` passed, `0` ASCII diagrams, `0` `language_mix`, Playwright `58` pages / `10` diagrams / `0` failed).
  - `pytest tests/ -v`: `25 passed in 8.78s` (`0` failed, `0` skipped).
  - `go vet ./...` and `go test -count=1 -p 1 -cover ./cmd/... ./internal/... ./docs/...`: all `13` packages passed (`cmd/server` `84.4%`, `internal/api` `85.5%`, `internal/approval` `73.3%`, `internal/audit` `94.2%`, `internal/auth` `92.0%`, `internal/core` `81.8%`, `internal/database` `79.2%`, `internal/gatekeeper` `77.0%`, `internal/jobs` `86.5%`, `internal/mcp` `83.5%`, `internal/plugins` `81.9%`, `internal/version` `89.8%`, `docs` `100.0%`).

### `ACT-081` — Diátaxis Documentation Portal, ASD-STE100 Runbooks & Versioned MkDocs Publishing (`Issue #162`)

- **Date**: 2026-11-23
- **GitHub Issue / Branch**: `#162` — `feat/issue-162-mkdocs-diataxis-publishing`
- **Request**: Implement a complete Diátaxis 4-quadrant documentation portal, ASD-STE100 Issue 9 how-to runbooks, exhaustive Reference specifications, Architecture/ADR/Deep-Dive Explanation docs, multi-version MkDocs Material build hooks (`main`, `v2.0.0`, `v2.1.0`), automated validation suites, IONOS SFTP CD workflows publishing to `https://api-executor.lightpath.fr/`, README portal links, and broken relative link cleanup in `docs/ACTION_LOGBOOK.md`.
- **Changes**:
  - Created the `docs/03-reference/` quadrant: [`docs/03-reference/index.md`](03-reference/index.md), [`docs/03-reference/configuration/config-schema-and-profiles.md`](03-reference/configuration/config-schema-and-profiles.md), [`docs/03-reference/api-and-cli/rest-mcp-endpoints-and-env.md`](03-reference/api-and-cli/rest-mcp-endpoints-and-env.md), and [`docs/03-reference/troubleshooting-codes/error-and-alert-matrix.md`](03-reference/troubleshooting-codes/error-and-alert-matrix.md).
  - Created the `docs/04-explanation/` quadrant: [`docs/04-explanation/index.md`](04-explanation/index.md), [`docs/04-explanation/architecture-overview/zero-trust-mcp-bastion-topology.md`](04-explanation/architecture-overview/zero-trust-mcp-bastion-topology.md), [`docs/04-explanation/design-decisions/adr-001-zero-trust-execution-and-bastion.md`](04-explanation/design-decisions/adr-001-zero-trust-execution-and-bastion.md), [`docs/04-explanation/design-decisions/adr-002-diataxis-versioned-mkdocs-publishing.md`](04-explanation/design-decisions/adr-002-diataxis-versioned-mkdocs-publishing.md), and [`docs/04-explanation/deep-dives/concurrency-timeouts-and-cryptographic-chains.md`](04-explanation/deep-dives/concurrency-timeouts-and-cryptographic-chains.md).
  - Coordinated alongside `docs/index.md`, `docs/01-tutorials/`, `docs/02-how-to-guides/`, `mkdocs.yml`, `scripts/build_versioned_docs.py`, `scripts/mkdocs_hooks.py`, `.github/workflows/docs-ci.yml`, `.github/workflows/docs-publish.yml`, and automated Diátaxis/MkDocs tests.
  - Updated [`README.md`](../README.md) with the `Docs Portal` badge and `Documentation Portal (Diátaxis & MkDocs Material)` navigation block while preserving all `docs/branding_test.go` markers.
  - Repaired 16 pre-existing broken relative links in [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) by replacing non-existent paths and bare directory links with inline code spans, and added `RCA-055` and `APP-023` to [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - `diataxis_check.py docs --strict --check-ste --lang en`: passed (`0 error(s), 0 warning(s) across 27 markdown file(s)`).
  - `ste_check.py --mode procedural --lang en` (all 5 `docs/02-how-to-guides/` runbooks): passed (`Result: 0 errors, 0 warnings.`).
  - `pytest tests/test_diataxis_documentation.py tests/test_mkdocs_publishing.py -v`: `23 passed in 13.32s` (`0 failed`, `0 skipped`).
  - `scripts/build_versioned_docs.py`: multi-version static build succeeded across `v2.1.0` (`latest`), `v2.0.0`, and `main` with `0` leaked source, secret, DB, or French-article files.
  - `go vet ./...`, `go test -count=1 -p 1 -cover ./...`, and `go test -count=1 ./tests/e2e/...`: all `14` Go packages passed (`cmd/server` `85.0%`, `docs` `100.0%`, `internal/api` `85.5%`, `internal/approval` `60.4%`, `internal/audit` `94.2%`, `internal/auth` `92.0%`, `internal/core` `82.0%`, `internal/database` `94.6%`, `internal/gatekeeper` `77.0%`, `internal/jobs` `85.5%`, `internal/mcp` `80.1%`, `internal/plugins` `83.3%`, `internal/version` `89.8%`, `tests/e2e` `11.923s`; standalone E2E `12.171s`).
  - PR-scoped `/ponytail-review`: `Verdict: Ship.` (`@verifier` post `#14`).

### `ACT-080` — Zero-Trust MCP Bastion E2E TLS 1.3 Security Suite & `SECURITY.md` Matrix Update
- **Timestamp (UTC)**: `2026-11-22T01:13:00Z`
- **GitHub Issue**: [#160](https://github.com/jmrenouard/api_executor/issues/160)
- **Branch**: `test/issue-160-bastion-e2e-security-suite`
- **Request**:
  - Certify the complete Zero-Trust MCP Bastion stack (HITL approvals `#146`/`#148`, MCP trace SHA-256 chain & deterministic replay `#150`/`#152`, pluggable `MicroLLM` `microllm.guard.v1` System-1 hook `#154`/`#156`, and read-only `CISBenchmarks` `cis.mcp.contract.v1` preset `#158`) with a full-stack real HTTPS TLS 1.3 E2E test suite, expanded API security audit & Prometheus cardinality tests, and updated `SECURITY.md` and `README.md` documentation.
- **Changes**:
  - Created [`tests/e2e/tier4_bastion_test.go`](../tests/e2e/tier4_bastion_test.go): Added `TestTier4_ZeroTrustMCPBastion_TLS13_FullLifecycle` running over real ECDSA HTTPS **TLS 1.3** (`min_version: "1.3"`, verified TLS 1.2 rejection and `tls.VersionTLS13` client negotiation) with `RequireAuth=true` and UID/GID `10001` sandbox, chaining `MicroLLM` (`allow`/`block`/`escalate` -> `x_abstain`), HITL distinct-approver/TOCTOU/single-use/replay checks, SHA-256 audit + MCP trace chain cross-verification, deterministic `dry_run`/`live` trace replay with `parent_trace_id` lineage, read-only `CISBenchmarks` MCP resource/prompt/flag-rejection/RBAC isolation, and `/metrics` zero-ID-leak verification.
  - Modified [`internal/api/security_audit_test.go`](../internal/api/security_audit_test.go): Wired `ApprovalStore` in `setupSecurityAuditEnv` and expanded unauthorized (`401` + fail-closed nil-manager), anti-privilege-escalation (`403` across `anonymous`, `viewer`, `operator`, `service_account`), and Prometheus cardinality fuzzing suites to cover `/api/v1/approvals*`, `/api/v1/mcp/traces/verify`, `/api/v1/mcp/traces/{id}/verify`, `/api/v1/mcp/traces/{id}/replay`, and `RecordGatekeeperEvaluation`.
  - Modified [`internal/api/handlers.go`](../internal/api/handlers.go): Fixed `RCA-054` data race detected by WSL2 `-race` by guarding value-receiver `activeConfig.Executor.ResolveTimeout` and `EffectiveDefaultTimeout` calls with `env.commandsMu.RLock()`.
  - Modified [`SECURITY.md`](../SECURITY.md) and [`README.md`](../README.md): Documented the Zero-Trust MCP Bastion architecture, expanded the RBAC matrix to 33 endpoints, updated REST API & test catalogs, and preserved 100% of `docs/branding_test.go` integrity markers.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Recorded `ACT-080` and `RCA-054`.
- **Result**:
  - Verified 100% pass across `go vet ./...`, all 14 Go packages (`go test -p 1 -cover ./...`), `go test -v ./docs/...`, `go test -v ./tests/e2e/...`, and WSL2 `CGO_ENABLED=1 go test -race`.
  - GitHub Issue [#160](https://github.com/jmrenouard/api_executor/issues/160).

---

### `ACT-079` — Add Read-Only `CISBenchmarks` Declarative MCP Audit Preset (Pillar 4)
- **Timestamp (UTC)**: `2026-11-22T01:00:00Z`
- **GitHub Issue**: [#158](https://github.com/jmrenouard/api_executor/issues/158)
- **Branch**: `feat/issue-158-cis-benchmarks-mcp-preset`
- **Request**:
  - Implement Pillar 4 of the Zero-Trust MCP Bastion roadmap: create the strictly read-only `CISBenchmarks` declarative MCP audit preset (`plugins/secops/cis-benchmarks-audit.yaml`, `configs/cis-benchmarks-audit.yaml`, `config.yaml` multi-config profile) aligned with `jmrenouard/cis_benchmarks_tools`'s finalized `cis.mcp.contract.v1` contract (commit `47f1660`), expose MCP resource `executor://cis-benchmarks/preset` and MCP prompt `cis-benchmark-audit`, and verify regex confinement, UID 10001 sandbox invariants, and scoped service-account RBAC.
- **Changes**:
  - Created [`plugins/secops/cis-benchmarks-audit.yaml`](../plugins/secops/cis-benchmarks-audit.yaml): Added declarative `SecOps` plugin (`id: "cis-benchmarks-audit"`) implementing the 4 read-only `cis.mcp.contract.v1` actions (`cis_list_targets`, `cis_audit_json`, `cis_audit_sarif`, `cis_remediate_dry_run`) invoking `audit-cis` via direct argv with pre-compiled regex allowlists (18 canonical targets, `en|fr`, `local|ssh`, `diff|sql|shell|ansible|json`, safe non-traversal output/report paths).
  - Created [`configs/cis-benchmarks-audit.yaml`](../configs/cis-benchmarks-audit.yaml) and updated [`config.yaml`](../config.yaml): Added hardened `version: "2.2.0"` CIS profile with TLS 1.3, UID/GID `10001` (`keep-id`) sandbox, zero `systemctl`, and read-only `audit-cis` command presets; registered `cis-benchmarks` under `multi_config.profiles`.
  - Created [`internal/mcp/cis_preset.go`](../internal/mcp/cis_preset.go) and updated [`internal/mcp/server.go`](../internal/mcp/server.go): Exposed read-only MCP resource `executor://cis-benchmarks/preset` and allowlist-validated MCP prompt `cis-benchmark-audit`.
  - Created [`internal/plugins/cis_preset_test.go`](../internal/plugins/cis_preset_test.go) and [`internal/api/cis_preset_test.go`](../internal/api/cis_preset_test.go), and updated [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go), [`internal/plugins/m2_stress_challenge_test.go`](../internal/plugins/m2_stress_challenge_test.go), [`internal/plugins/m2_adversarial_security_test.go`](../internal/plugins/m2_adversarial_security_test.go), [`internal/api/m2_stress_challenge_test.go`](../internal/api/m2_stress_challenge_test.go), [`internal/mcp/server_test.go`](../internal/mcp/server_test.go), [`internal/core/config_test.go`](../internal/core/config_test.go), and [`docs/branding_test.go`](branding_test.go): Verified catalog count (`282` declarative plugins, `SecOps: 29`), adversarial shell/traversal/forbidden-flag rejection, sandbox/version invariants, MCP resource/prompt schemas, and `plugin:cis-benchmarks-audit:*` service-account RBAC isolation.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-079`.
- **Result**:
  - Verified 100% pass across all 14 Go packages (`go test -p 1 -cover ./...`, `go vet ./...`, and WSL2 `CGO_ENABLED=1 go test -race`).
  - GitHub Issue [#158](https://github.com/jmrenouard/api_executor/issues/158).

---

### `ACT-078` — Wire `MicroLLM` System-1 Pre-Execution Hook with `x_abstain` Escalation to HITL (Pillar 3B)
- **Timestamp (UTC)**: `2026-11-22T01:33:00Z`
- **GitHub Issue**: [#156](https://github.com/jmrenouard/api_executor/issues/156)
- **Branch**: `feat/issue-156-system1-hook-hitl-escalation`
- **Request**:
  - Wire the pluggable System-1 `MicroLLM` (`microllm.guard.v1`) gatekeeper into `cmd/server/main.go`, synchronous REST command/plugin handlers, async job submission, and `MCPServer.handleToolCall`, strictly enforcing evaluation order (Auth -> RBAC -> Pre-Approved `approval_id` -> Static HITL -> System-1 Gatekeeper -> Sandboxed Execution) with fail-closed `x_abstain` -> HITL escalation and SHA-256 audit/trace forensic metadata.
- **Changes**:
  - Modified [`internal/mcp/server.go`](../internal/mcp/server.go) and [`internal/mcp/trace_integrity.go`](../internal/mcp/trace_integrity.go): Added `CommandLine` on `ApprovalGateRequest`, `GatekeeperDecision`/`GatekeeperRiskScore`/`GatekeeperLatencyMs` on `ApprovalGateDecision` and `MCPTrace` (with idempotent SQLite migration and `ComputeTraceHash` inclusion), and propagated gatekeeper metadata into `MCPTrace` and MCP `AuditEvent`.
  - Modified [`internal/api/approval_handlers.go`](../internal/api/approval_handlers.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/plugin_handlers.go`](../internal/api/plugin_handlers.go), [`internal/api/job_handlers.go`](../internal/api/job_handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go): Implemented unified `enforcePreExecutionGates`, updated `NewMCPApprovalGate`, constructed and cleaned up `Gatekeeper` in `initializeServerEnv`, and wired System-1 evaluation + `x_abstain` HITL escalation (failing closed `403` when HITL is disabled).
  - Created [`internal/api/gatekeeper_integration_test.go`](../internal/api/gatekeeper_integration_test.go): Verified `allow`, `deny`/`block`, `x_abstain`/`escalate` -> HITL approve -> single-use consume -> replay rejection, fail-closed `x_abstain` with HITL disabled, RBAC-before-System-1, static-HITL-before-System-1, and dual SHA-256 chain integrity.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-078`.
- **Result**:
  - Verified 100% pass across all 14 Go packages (`go test -p 2 -cover ./...`, `go vet ./...`, and WSL2 `CGO_ENABLED=1 go test -race`).
  - GitHub Issue [#156](https://github.com/jmrenouard/api_executor/issues/156).

---

### `ACT-077` — Pluggable `MicroLLM` (`microllm.guard.v1`) System-1 Gatekeeper Contract and Local HTTP/CLI Adapters (Pillar 3A)
- **Timestamp (UTC)**: `2026-11-22T01:22:00Z`
- **GitHub Issue**: [#154](https://github.com/jmrenouard/api_executor/issues/154)
- **Branch**: `feat/issue-154-microllm-gatekeeper-adapters`
- **Request**:
  - Implement Pillar 3A of the Zero-Trust MCP Bastion roadmap: standalone `internal/gatekeeper/` package conforming to `jmrenouard/MicroLLM`'s finalized `microllm.guard.v1` contract (`POST /v1/guard/evaluate` + `microllm-guard` CLI with exit codes `0`/`2`/`3`/`1`), loopback SSRF confinement, non-root `SandboxConfig` UID 10001 enforcement, `64 KiB` response caps, fail-closed normalization, `GatekeeperConfig` + redacted `SanitizedGatekeeperConfig`, and zero-allocation Prometheus telemetry.
- **Changes**:
  - Created [`internal/gatekeeper/gatekeeper.go`](../internal/gatekeeper/gatekeeper.go), [`internal/gatekeeper/http_client.go`](../internal/gatekeeper/http_client.go), and [`internal/gatekeeper/cli_client.go`](../internal/gatekeeper/cli_client.go): Implemented `Gatekeeper`, `NoopGatekeeper`, `HTTPGatekeeper` (strict `extra="forbid"` request payload, keep-alive transport, loopback-only default, redirect block, `64 KiB` cap), and `CLIGatekeeper` (direct argv `exec.CommandContext`, `ConfigureCommandProcessGroupAndSandbox`, bounded stdout, exit-code cross-validation).
  - Modified [`internal/core/config.go`](../internal/core/config.go) and [`internal/api/config_handlers.go`](../internal/api/config_handlers.go): Added `GatekeeperConfig`, `DefaultGatekeeperConfig`, and `SanitizedGatekeeperConfig` redacting all custom headers to `[REDACTED]`.
  - Created [`internal/api/gatekeeper_metrics.go`](../internal/api/gatekeeper_metrics.go): Registered bounded zero-alloc `gatekeeper_decisions_total{decision,channel}` and `gatekeeper_latency_seconds{mode}`.
  - Created [`internal/gatekeeper/gatekeeper_test.go`](../internal/gatekeeper/gatekeeper_test.go) and [`internal/api/gatekeeper_metrics_test.go`](../internal/api/gatekeeper_metrics_test.go): Added `microllm.guard.v1` HTTP/CLI contract tests, SSRF tests, fail-closed matrix, localhost `< 5 ms` benchmark, header redaction test, and `0 allocs/op` metric verification.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-077`.
- **Result**:
  - Verified 100% pass across all 14 Go packages (`go test -p 2 -cover ./...`, `go vet ./...`, localhost latency benchmark `< 5 ms`, and WSL2 `CGO_ENABLED=1 go test -race`).
  - GitHub Issue [#154](https://github.com/jmrenouard/api_executor/issues/154).

---

### `ACT-076` — Deterministic MCP Trace Replay Engine and REST Endpoint (Pillar 2B)
- **Timestamp (UTC)**: `2026-11-22T01:10:00Z`
- **GitHub Issue**: [#152](https://github.com/jmrenouard/api_executor/issues/152)
- **Branch**: `feat/issue-152-mcp-trace-replay-engine`
- **Request**:
  - Implement a deterministic MCP trace replay engine (`internal/mcp/replay.go`) supporting zero-side-effect `dry_run` verification (default) and strictly `admin`-gated `live` replay with SHA-256 output comparison and append-only trace/audit lineage (`parent_trace_id`), exposed via `POST /api/v1/mcp/traces/{trace_id}/replay` with Prometheus route normalization.
- **Changes**:
  - Created [`internal/mcp/replay.go`](../internal/mcp/replay.go): Implemented `ReplayMode`, `ReplayOptions`, `ReplayReport`, `ParseReplayMode`, ephemeral-`traceId`-normalized deterministic output comparison, dry-run eligibility checking, fail-closed integrity gating, and live replay linking `ParentTraceID` while preserving original traces verbatim and recording `mcp.trace_replay` SHA-256 audit events.
  - Modified [`internal/mcp/server.go`](../internal/mcp/server.go) and [`internal/mcp/trace_integrity.go`](../internal/mcp/trace_integrity.go): Added `ParentTraceID` on `MCPTrace`, SQLite schema + idempotent migration (`parent_trace_id`), included `ParentTraceID` in `ComputeTraceHash`, and extracted `handleJSONRPCInternal` to share full `ToolAuthorizer`, HITL `ApprovalGate`, and sandbox pipelines.
  - Modified [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go) and [`internal/api/router.go`](../internal/api/router.go): Added `handleMCPTraceReplay` (`POST /api/v1/mcp/traces/{trace_id}/replay`) enforcing strict authenticated `admin` gating for `mode: "live"`, and normalized `/api/v1/mcp/traces/:trace_id/replay` in `normalizeMetricPath`.
  - Created [`internal/mcp/replay_test.go`](../internal/mcp/replay_test.go) and updated [`internal/api/mcp_test.go`](../internal/api/mcp_test.go) and [`internal/api/router_test.go`](../internal/api/router_test.go).
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-076`.
- **Result**:
  - Verified 100% pass across all 13 Go packages (`go test -p 2 -cover ./...`, `go vet ./...`, and WSL2 `CGO_ENABLED=1 go test -race`).
  - GitHub Issue [#152](https://github.com/jmrenouard/api_executor/issues/152).

---

### `ACT-075` — SHA-256 Hash Chaining and Audit Cross-Verification for MCP Traces (Pillar 2A)
- **Timestamp (UTC)**: `2026-11-22T01:03:00Z`
- **GitHub Issue**: [#150](https://github.com/jmrenouard/api_executor/issues/150)
- **Branch**: `feat/issue-150-mcp-trace-sha256-chain`
- **Request**:
  - Add deterministic SHA-256 canonical request/response digests and hash chaining (`PrevTraceHash` -> `TraceHash`) to `MCPTrace` cross-linked with `AuditEvent.EntryHash`, persist across SQLite (with idempotent migration) and JSONL, add read-only `mcp_trace_verify` MCP tool, and expose `GET /api/v1/mcp/traces/verify` and `GET /api/v1/mcp/traces/{trace_id}/verify` with RBAC and bounded Prometheus route normalization.
- **Changes**:
  - Created [`internal/mcp/trace_integrity.go`](../internal/mcp/trace_integrity.go): Added `MCPTraceGenesisHash`, `ErrTraceNotFound`, `CanonicalJSONSHA256`, `ComputeTraceHash`, `VerifyTraceChain()`, and `VerifyTraceIntegrity(traceID)` verifying payload digests, chain linkage, and audit cross-link continuity.
  - Modified [`internal/mcp/server.go`](../internal/mcp/server.go): Extended `MCPTrace` with `RequestSHA256`, `ResponseSHA256`, `PrevTraceHash`, `TraceHash`, and `AuditEntryHash`, added idempotent `ensureMCPTracesColumns` SQLite migration, wired atomic chain recording + `ClearTraces` genesis reset, and added the `mcp_trace_verify` read-only MCP tool.
  - Modified [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go) and [`internal/api/router.go`](../internal/api/router.go): Added `MCPTracesVerifyHandler`, subroute dispatch for `/api/v1/mcp/traces/{trace_id}/verify`, and ordered route normalization in `normalizeMetricPath`.
  - Created [`internal/mcp/trace_integrity_test.go`](../internal/mcp/trace_integrity_test.go) and updated [`internal/api/mcp_test.go`](../internal/api/mcp_test.go) and [`internal/api/router_test.go`](../internal/api/router_test.go).
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-075`.
- **Result**:
  - Verified 100% pass across all 13 Go packages (`go test -cover ./...`, `go vet ./...`, and WSL2 `CGO_ENABLED=1 go test -race` including real SQLite legacy schema migration).
  - GitHub Issue [#150](https://github.com/jmrenouard/api_executor/issues/150).

---

### `ACT-074` — HITL Pre-Execution Approval Gate Across Command, Plugin, Job, and MCP Paths (Pillar 1B)
- **Timestamp (UTC)**: `2026-11-22T00:56:00Z`
- **GitHub Issue**: [#148](https://github.com/jmrenouard/api_executor/issues/148)
- **Branch**: `feat/issue-148-hitl-pre-execution-gate`
- **Request**:
  - Enforce a fail-closed Human-in-the-Loop (HITL) pre-execution approval gate across `ExecuteCommandHandler`, `PluginExecuteHandler`, `SubmitJobHandler`, and `MCPServer.handleToolCall` (`tools/call`) strictly after RBAC authorization and before any subprocess/plugin execution or job enqueueing, bound by canonical `payload_sha256` and single-use atomic consumption.
- **Changes**:
  - Modified [`internal/mcp/server.go`](../internal/mcp/server.go): Added decoupled `ApprovalGate` callback (`ApprovalGateRequest`, `ApprovalGateDecision`, `SetApprovalGate`, `HasApprovalGate`, `extractMCPApprovalArgs`) and enforced it after `ToolAuthorizer` across `tools/call` handlers, returning structured `pending_approval` challenges or fail-closed errors.
  - Modified [`internal/api/approval_handlers.go`](../internal/api/approval_handlers.go): Added `ApprovalChallengeResponse`, `extractApprovalID`, shared `enforceApprovalGate`, `withMCPApprovalContext`, and `NewMCPApprovalGate` (preserving canonical username identity across MCP->REST separation of duties).
  - Modified [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/plugin_handlers.go`](../internal/api/plugin_handlers.go), [`internal/api/job_handlers.go`](../internal/api/job_handlers.go), [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go): Wired HITL enforcement into all four execution channels with `approval_id` / `X-Approval-ID` / `_approval_id` support.
  - Created [`internal/api/approval_gate_test.go`](../internal/api/approval_gate_test.go) and updated [`internal/mcp/server_test.go`](../internal/mcp/server_test.go): Added cross-channel HITL gate, anti-TOCTOU payload tampering, distinct-approver MCP->REST, RBAC-before-HITL, and backward-compatibility tests.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-074`.
- **Result**:
  - Verified 100% pass across all 13 Go packages (`go test -cover ./...`, `go vet ./...`, and WSL2 `CGO_ENABLED=1 go test -race`).
  - GitHub Issue [#148](https://github.com/jmrenouard/api_executor/issues/148).

---

### `ACT-073` — HITL Approval Domain Store, Policy Engine, and REST Management API (Pillar 1A)
- **Timestamp (UTC)**: `2026-11-22T00:48:00Z`
- **GitHub Issue**: [#146](https://github.com/jmrenouard/api_executor/issues/146)
- **Branch**: `feat/issue-146-hitl-approval-core-api`
- **Request**:
  - Implement Pillar 1A of the Zero-Trust MCP Bastion roadmap: core HITL approval domain package (`internal/approval/`), `ApprovalConfig` and `SanitizedApprovalConfig` in `internal/core/config.go`, RBAC scopes `approvals:read` and `approvals:decide` in `internal/auth/manager.go`, and administrative REST endpoints (`/api/v1/approvals`, `/api/v1/approvals/{id}`, `/api/v1/approvals/{id}/approve`, `/api/v1/approvals/{id}/reject`) with bounded memory, separation of duties, constant-time SHA-256 payload digest validation, SHA-256 audit logging, and Prometheus route normalization.
- **Changes**:
  - Created [`internal/approval/policy.go`](../internal/approval/policy.go): Added `Status`, `Channel`, `Target`, canonical `ComputePayloadSHA256`, `ConstantTimeDigestEqual`, and `Policy.RequiresApproval` across command, plugin, job, and MCP channels.
  - Created [`internal/approval/store.go`](../internal/approval/store.go): Implemented concurrency-safe `Store` with bounded pending queue (`max_pending`, default `500`), bounded terminal history pruning, automatic TTL expiration, separation-of-duties self-approval denial, atomic single-use `Consume`, SQLite `approval_requests` persistence with pure-Go in-memory fallback (`CGO_ENABLED=0`), and SHA-256 audit recording.
  - Created [`internal/approval/approval_test.go`](../internal/approval/approval_test.go): Added unit tests covering policy matching, canonical digests, lifecycle on in-memory/database backends, self-approval rejection, payload mismatch rejection, TTL expiration, queue cap, and concurrent single-use `Consume` race safety.
  - Modified [`internal/core/config.go`](../internal/core/config.go) and [`internal/core/config_test.go`](../internal/core/config_test.go): Added `ApprovalConfig`, `DefaultApprovalConfig`, `SanitizedApprovalConfig`, `CommandDefinition.RequireApproval`, and YAML/default tests.
  - Modified [`internal/auth/manager.go`](../internal/auth/manager.go): Added `ScopeApprovalsRead` and `ScopeApprovalsDecide`.
  - Created [`internal/api/approval_handlers.go`](../internal/api/approval_handlers.go) and [`internal/api/approval_test.go`](../internal/api/approval_test.go): Implemented `ApprovalsHandler` and `ApprovalSubroutesHandler` enforcing RBAC and admin-only decisions, plus HTTP/metric tests.
  - Modified [`internal/api/config_handlers.go`](../internal/api/config_handlers.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go): Wired `ApprovalStore` into `APIEnv`, exposed `Approval` in sanitized config responses, mounted `/api/v1/approvals*` routes, and normalized `/api/v1/approvals/:id/{approve,reject}` in `normalizeMetricPath`.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) and [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `APP-022` and `ACT-073`.
- **Result**:
  - Verified 100% pass across all 13 Go packages (`go test -cover ./...`, `internal/approval`, `internal/api`, `internal/core`, `cmd/server`, `tests/e2e`, `docs`).
  - GitHub Issue [#146](https://github.com/jmrenouard/api_executor/issues/146).

---

### `ACT-072` — Zero-Allocation `RecordActionCallWithMode`, Label Normalization Deduplication, and Ponytail Audit of `internal/api/job_metrics.go`
- **Timestamp (UTC)**: `2026-11-15T21:40:00Z`
- **GitHub Issue**: [#144](https://github.com/jmrenouard/api_executor/issues/144)
- **Branch**: `perf/issue-144-zero-alloc-job-action-metrics`
- **Request**:
  - Perform a Ponytail audit of `internal/api/job_metrics.go` and its direct telemetry peers in `internal/api/router.go`.
  - Minimize heap allocations on `RecordActionCallWithMode` (`0 B/op, 0 allocs/op` in steady state) and eliminate all redundant label normalizations across `RecordJobExecution`, `recordActionCall`, and `RecordActionCallWithMode`.
  - Bound `job_executions_total` `status` label cardinality, make metric getters strictly read-only without mutating `dynamicActions` or materializing phantom zero-valued series, initialize `job_workers_total` at router startup, and eliminate heap escape in `NewJobMetricsReporter()`.
- **Changes**:
  - Modified [`internal/api/job_metrics.go`](../internal/api/job_metrics.go): Added zero-allocation bounded `normalizeJobStatus`, eliminated duplicate `normalizeActionLabel` and intermediate status mapping in `RecordJobExecution` by forwarding directly to `recordActionModeNormalized`, switched `apiJobMetricsReporter` to value receivers with package-level singleton `defaultJobMetricsReporter`, and guarded `GetJobExecutionCount` with `isKnownActionLabel` so reads never mutate `dynamicActions` or materialize phantom series.
  - Modified [`internal/api/router.go`](../internal/api/router.go): Switched `actionLabelsMu` to `sync.RWMutex` with read-fast-path and `strings.Clone` in `normalizeActionLabel` plus ASCII byte control-char check, added `isKnownActionLabel`, zero-allocation `normalizeModeLabel`, `normalizeModeOutcome`, and `recordActionModeNormalized`, updated `recordActionCall` to normalize `action` once before calling `recordActionModeNormalized`, made `GetActionMetricsSnapshot` and `GetActionModeCallCount` side-effect-free, and initialized `job_workers_total` / queue gauges in `NewRouter`.
  - Modified [`internal/api/metrics_timeout_test.go`](../internal/api/metrics_timeout_test.go): Added `TestJobAndActionModeMetrics_ZeroAllocAndNormalization` (`testing.AllocsPerRun`, status bounding, read-path side-effect isolation, startup `job_workers_total`) and `BenchmarkRecordActionCallWithMode` / `BenchmarkRecordJobExecution`.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Added `RCA-053` and `IMP-020`.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-072`.
- **Result**:
  - 100% pass rate across all 12 Go packages (`rtk bypass go test -cover ./...`), including `tests/e2e` and `docs` (`100.0%`), with `internal/api` statement coverage increased from `87.3%` to `87.5%` (`cmd/server` `86.3%`, `internal/audit` `94.2%`, `internal/auth` `92.0%`, `internal/core` `83.2%`, `internal/database` `94.6%`, `internal/jobs` `85.5%`, `internal/mcp` `92.7%`, `internal/plugins` `83.0%`, `internal/version` `89.8%`).
  - Benchmarks (`go test -bench="BenchmarkRecordActionCallWithMode|BenchmarkRecordJobExecution" -benchmem ./internal/api`): `CanonicalSync` `118.0 ns/op`, `MixedCaseAsync` `133.6 ns/op` (down from `169.1 ns/op, 24 B/op, 2 allocs/op`), `ParallelSyncAndAsync` `111.3 ns/op` (down from `160.6 ns/op`), and `JobCompleted` `287.4 ns/op` — all `0 B/op, 0 allocs/op`.
  - Independent `code-reviewer` subagent approved the diff with 0 findings.
  - GitHub Issue [#144](https://github.com/jmrenouard/api_executor/issues/144).

---

### `ACT-071` — Conditional Config Version Endpoint Path & Enriched `GET /api/v1/version`
- **Timestamp (UTC)**: `2026-11-15T21:07:00Z`
- **GitHub Issue**: [#142](https://github.com/jmrenouard/api_executor/issues/142)
- **Branch**: `feat/issue-142-config-version-path-and-version-endpoint`
- **Request**:
  - Expose a conditional configuration version endpoint (`GET /api/v1/config/version`, `GET /api/v1/configs/{profile}/version`, and custom `config_version_path` / `multi_config.version_path`) that returns `200 OK` ONLY when a configuration version (`version` or `config_version`) is declared and returns `404 Not Found` otherwise.
  - Enrich `GET /api/v1/version` (`internal/version` + `internal/api/version_handler.go`) with optional (`omitempty`) `config_version`, `config_version_path`, and `config_file` metadata when the resolved profile defines a version, plus a zero-subprocess pure-Go `.git/HEAD` fallback (`resolveGitCommitFromDotGit`) when `vcs.revision` is unavailable.
  - Preserve public unauthenticated probe access on both endpoints when `auth.require_auth: true`, enforce `405 Method Not Allowed` with `Allow: GET`, normalize conditional config version paths in `normalizeMetricPath` before generic `/api/v1/config/:profile` matching, and declare `version: "2.2.0"` across repository YAML configurations (`config.yaml`, `configs/ubuntu-tasks.yaml`, `configs/redhat-tasks.yaml`).
  - Update governance registers (`docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`), regression tests (`docs/branding_test.go`), and project documentation (`PROJECT.md`, `README.md`).
- **Changes**:
  - Modified [`internal/core/config.go`](../internal/core/config.go): Added `DefaultConfigVersionPath = "/api/v1/config/version"`, `Config.Version`, `Config.ConfigVersion`, `Config.ConfigVersionPath`, `Config.SourcePath` (populated in `LoadConfig`), `MultiConfig.VersionPath`, `EffectiveVersion()`, `EffectiveVersionPath()`, `profileVersionPath()`, `MultiConfigManager.GetProfilePath()`, and conditional version fields on `ConfigProfileSummary` and `SanitizedConfigView`.
  - Modified [`internal/core/config_test.go`](../internal/core/config_test.go): Added `TestConfig_EffectiveVersionAndPath`, `TestLoadConfig_SourcePathAndRepoConfigs`, and `TestMultiConfigManager_GetProfilePathAndConditionalVersion`.
  - Modified [`internal/version/version.go`](../internal/version/version.go): Added optional `ConfigVersion`, `ConfigVersionPath`, and `ConfigFile` (`omitempty`) fields to `VersionResponse` and implemented pure-Go `.git/HEAD` fallback (`resolveGitCommitFromDotGit`, `resolveGitCommitFromDir`, `lookupPackedRef`, `isHexSHA`) invoked only inside `resolveInfo()`.
  - Modified [`internal/version/version_test.go`](../internal/version/version_test.go): Added `TestResolveInfo_TempVersionFile`, `TestResolveInfo_RealRepoGitCommit`, `TestResolveGitCommitFromDir`, and `TestVersionResponse_ConfigFieldsJSON`.
  - Modified [`config.yaml`](../config.yaml), [`configs/ubuntu-tasks.yaml`](../configs/ubuntu-tasks.yaml), and [`configs/redhat-tasks.yaml`](../configs/redhat-tasks.yaml): Added `version: "2.2.0"` across all three configs and `multi_config.version_path: "/api/v1/config/version"` in `config.yaml`.
  - Modified [`internal/api/version_handler.go`](../internal/api/version_handler.go): Added `ConfigVersionResponse`, `parseConfigVersionPath`, `effectiveConfigVersionPathForProfile`, `resolveConfigVersionTarget`, `ConfigVersionHandler`, `Allow: GET` on 405, and conditional config metadata population in `VersionHandler`.
  - Modified [`internal/api/config_handlers.go`](../internal/api/config_handlers.go): Updated `buildFallbackSanitizedView` to preserve `cfg.SourcePath` and conditional version fields, and updated `ConfigHandler` to delegate `/version` routes via `parseConfigVersionPath` to `ConfigVersionHandler`.
  - Modified [`internal/api/router.go`](../internal/api/router.go): Added `/api/v1/config/version` and `/api/v1/configs/version` to `knownStaticPaths`, normalized unscoped (`/api/v1/config/version`) and profile-scoped (`/api/v1/config/:profile/version`) routes in `normalizeMetricPath`, mounted explicit static handlers, and dynamically mounted deduplicated non-empty `EffectiveVersionPath()` routes in `NewRouter`.
  - Modified [`internal/api/version_test.go`](../internal/api/version_test.go): Added 7 comprehensive test suites (`TestVersionHandler_ConditionalConfigVersionFields`, `TestConfigVersionHandler_SuccessAndProfileResolution`, `TestConfigVersionHandler_ConditionalNotFound`, `TestVersionAndConfigVersionHandlers_MethodNotAllowed`, `TestConfigVersionHandler_PublicUnauthenticatedAccessWhenRequireAuthTrue`, `TestNormalizeMetricPath_VersionAndConfigVersionRoutes`, `TestVersionEndpoints_FullHTTPIntegrationWithRepoConfigs`).
  - Modified [`internal/api/config_handlers_test.go`](../internal/api/config_handlers_test.go): Added `TestConfigHandler_ConditionalVersionFields_FallbackAndMultiConfig` and `TestConfigHandler_DelegatesVersionRoutes`.
  - Modified [`tests/e2e/tier1_feature_test.go`](../tests/e2e/tier1_feature_test.go): Added `TestTier1_F9_ConfigVersionEndpoint_ConditionalAndProfileScoped`.
  - Modified [`docs/branding_test.go`](../docs/branding_test.go): Added `TestConfigVersionDeclarationsAndAPIDocumentation` asserting YAML `version: "2.2.0"` and `version_path: "/api/v1/config/version"` declarations plus `README.md` / `PROJECT.md` coverage.
  - Modified [`PROJECT.md`](../PROJECT.md) and [`README.md`](../README.md): Documented enriched `GET /api/v1/version`, conditional `GET /api/v1/config/version` / `GET /api/v1/configs/{profile}/version`, `GET /api/v1/config`, interface contracts, and code layout updates.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Added `IMP-019` and `APP-021`.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-071`.
- **Result**:
  - 100% test pass rate across all 12 packages (`go test -v ./...` and `go test -cover ./...`): 362 top-level tests and 425 subtests (787 total test cases, 0 failures, 0 skips).
  - Package statement coverages: `docs` (`100.0%`, 8 tests), `internal/version` (`89.8%`, 11 tests), `internal/api` (`87.3%`), `internal/core` (`83.2%`, 47 tests), `cmd/server` (`86.3%`), `internal/audit` (`94.2%`), `internal/auth` (`92.0%`), `internal/database` (`94.6%`), `internal/jobs` (`86.4%`), `internal/mcp` (`92.7%`), `internal/plugins` (`83.0%`), and `tests/e2e` passing 100%.
  - GitHub Issue [#142](https://github.com/jmrenouard/api_executor/issues/142).

---

### `ACT-070` — Rootless Container Sandbox by Default (--userns=keep-id / UID 10001)
- **Timestamp (UTC)**: `2026-11-12T23:30:00Z`
- **GitHub Issue**: [#140](https://github.com/jmrenouard/api_executor/issues/140)
- **Branch**: `feat/issue-140-rootless-container-sandbox-default`
- **Request**:
  - Implement Proposal #10: Rootless Container Sandbox by Default (`--userns=keep-id` / UID 10001).
  - Enforce rootless container sandbox execution by default (UID/GID `10001`, `--userns=keep-id` / non-root user namespace isolation) across Dockerfiles, docker-compose manifests, and core configuration, explicitly forbidding root privileges (UID 0 / GID 0).
  - Add `SandboxConfig` to `internal/core/config.go` with default values: `Enabled: true`, `EnforceNonRoot: true`, `UID: 10001`, `GID: 10001`, `UserNS: "keep-id"`, `UserNSMode: "keep-id"`, `DropPrivileges: true`, `NoNewPrivileges: true`, and `DropCaps: true`.
  - Add validation logic (`Validate()`) rejecting root execution (`UID == 0` or `GID == 0`) with `ErrRootExecutionForbidden` when sandbox is enabled, and validating UserNS modes (`"keep-id"`, `"auto"`, `""`, `"nomap"`, rejecting `"host"`).
  - Include `SanitizedSandboxConfig` in `SanitizedConfigView` for client and Web Administration Console inspection.
  - Update `internal/core/executor_unix.go` and `internal/core/executor_windows.go` with `ConfigureCommandProcessGroupAndSandbox` to drop process privileges to UID 10001 when running as root on Unix, and prevent privilege escalation on all platforms.
  - Harmonize all Dockerfiles (`Dockerfile`, `docker/Dockerfile.redhat`, `docker/Dockerfile.ubuntu`) to deterministically create `appgroup` (GID 10001) and `appuser` (UID 10001), use `--chown=10001:10001` on copies, pre-create `/app/data`, and drop to `USER 10001:10001`.
  - Update `docker-compose.os-test.yml` with `user: "10001:10001"`, `userns_mode: "keep-id"`, `security_opt: ["no-new-privileges:true"]`, and `cap_drop: ["ALL"]`.
  - Create `docker-compose.yml` and `docker-compose.prod.yml` with hardened rootless defaults.
  - Update `config.yaml`, `configs/ubuntu-tasks.yaml`, and `configs/redhat-tasks.yaml` with the default `sandbox:` block.
  - Add unit tests in `internal/core/config_test.go` and `internal/core/executor_test.go` covering default sandbox config, rejection of UID 0, user namespace validation, sanitized view, and container runtime wrapping.
  - Add manifest regression tests in `docs/branding_test.go` (`TestRootlessContainerSandboxManifestsAndDockerfiles`) validating deterministic UID/GID 10001, compose isolation directives, and documentation markers.
  - Verify 100% test pass rate across all unit, integration, documentation, and E2E test suites (`go test -v -cover ./...` and `go test -v ./tests/e2e/...`).
- **Changes**:
  - Modified [`internal/core/config.go`](../internal/core/config.go): Added `SandboxConfig`, `DefaultSandboxConfig()`, `Validate()`, `SanitizedSandboxConfig`, `CommandDefinition.Sandbox`, and wired `SanitizedView`.
  - Modified [`internal/core/config_test.go`](../internal/core/config_test.go): Added `TestSandboxConfig_Defaults`, `TestSandboxConfig_Validation`, and `TestSandboxConfig_SanitizedView`.
  - Modified [`internal/core/executor.go`](../internal/core/executor.go): Added `ErrRootExecutionForbidden`, `WrapContainerSandboxCommand`, and sandbox enforcement in `ExecuteCommandWithContext`.
  - Modified [`internal/core/executor_unix.go`](../internal/core/executor_unix.go): Configured `cmd.SysProcAttr.Credential` dropping privileges to UID 10001 when running on Unix as root.
  - Modified [`internal/core/executor_windows.go`](../internal/core/executor_windows.go): Added `ConfigureCommandProcessGroupAndSandbox` preserving process tree cancellation on Windows.
  - Modified [`internal/core/executor_test.go`](../internal/core/executor_test.go): Added `TestExecutor_RejectRootPrivilegeEscalation`, `TestExecutor_ConfigureCommandProcessGroupAndSandbox`, `TestWrapContainerSandboxCommand_Podman`, `TestWrapContainerSandboxCommand_Docker`, and `TestWrapContainerSandboxCommand_RootRejected`.
  - Modified [`Dockerfile`](../Dockerfile): Enforced deterministic `--chown=10001:10001`, pre-created `/app/data`, and set `USER 10001:10001`.
  - Modified [`docker/Dockerfile.redhat`](../docker/Dockerfile.redhat): Enforced `groupadd -g 10001`, `useradd -u 10001`, `--chown=10001:10001`, `/app/data`, `USER 10001:10001`, and `HEALTHCHECK`.
  - Modified [`docker/Dockerfile.ubuntu`](../docker/Dockerfile.ubuntu): Enforced `groupadd -g 10001`, `useradd -u 10001`, `--chown=10001:10001`, `/app/data`, `USER 10001:10001`, and `HEALTHCHECK`.
  - Modified [`docker-compose.os-test.yml`](../docker-compose.os-test.yml): Added `user: "10001:10001"`, `userns_mode: "keep-id"`, `security_opt: ["no-new-privileges:true"]`, and `cap_drop: ["ALL"]`.
  - Created [`docker-compose.yml`](../docker-compose.yml): Added canonical rootless development compose manifest.
  - Created [`docker-compose.prod.yml`](../docker-compose.prod.yml): Added canonical rootless production compose manifest.
  - Modified [`config.yaml`](../config.yaml): Declared `sandbox:` configuration block.
  - Modified [`configs/ubuntu-tasks.yaml`](../configs/ubuntu-tasks.yaml): Declared `sandbox:` configuration block.
  - Modified [`configs/redhat-tasks.yaml`](../configs/redhat-tasks.yaml): Declared `sandbox:` configuration block.
  - Modified [`docs/branding_test.go`](../docs/branding_test.go): Added `TestRootlessContainerSandboxManifestsAndDockerfiles` asserting UID 10001, compose isolation parameters, and non-root USER directives.
  - Modified [`PROJECT.md`](../PROJECT.md): Marked Milestone M6 (Proposal #10) as `DONE`.
  - Modified [`docs/RCA_REGISTER.md`](../docs/RCA_REGISTER.md): Added `IMP-018`, `APP-020`, `IDEA-021`, and `IDEA-022`.
  - Modified [`docs/ACTION_LOGBOOK.md`](../docs/ACTION_LOGBOOK.md): Recorded `ACT-070`.
- **Result**:
  - 100% test pass rate across all packages with zero regressions: 726 unit/docs tests + 96 E2E tests (822 tests total).
  - Verified rootless sandbox validation and deterministic UID 10001 enforcement across all container images and compose manifests.
  - GitHub Issue [#140](https://github.com/jmrenouard/api_executor/issues/140).

---

### `ACT-069` — Cryptographic Docker Image Signing with Cosign via GitHub Actions OIDC
- **Timestamp (UTC)**: `2026-11-12T22:56:00Z`
- **GitHub Issue**: [#138](https://github.com/jmrenouard/api_executor/issues/138)
- **Branch**: `feat/issue-138-cosign-image-signing`
- **Request**:
  - Implement Proposal #9: Cryptographic Docker Image Signing with Cosign (GitHub Actions OIDC).
  - Update `.github/workflows/docker-publish.yml` to automate OCI container image digest signing with Sigstore Cosign (`sigstore/cosign-installer` + `cosign sign --yes`) using GitHub Actions OIDC.
  - Enforce least-privilege security permissions: Keep top-level permissions strictly read-only (`permissions: contents: read`), scoping `contents: read`, `packages: write`, and `id-token: write` exclusively to the `docker-hub-publish` job.
  - Integrate official `sigstore/cosign-installer@v3.8.0` action step after checkout.
  - Configure `docker/build-push-action@v6` with explicit step identifier `id: build-and-push` to expose immutable multi-platform manifest list digest (`steps.build-and-push.outputs.digest`).
  - Add container image signing step invoking `echo "${TAGS}" | xargs -I {} cosign sign --yes {}@${DIGEST}` with `env: TAGS: ${{ steps.meta.outputs.tags }}`, `DIGEST: ${{ steps.build-and-push.outputs.digest }}`, and `COSIGN_YES: "true"`, providing cryptographic supply chain integrity and Sigstore Rekor transparency log attestation.
  - Add regression test `TestDockerPublishWorkflowCosignSigningAndLeastPrivilege` in `docs/branding_test.go` verifying top-level least-privilege read permissions, job-scoped `id-token: write` permission, presence of `sigstore/cosign-installer`, `id: build-and-push`, and `cosign sign --yes` commands.
  - Verify 100% pass across all unit, integration, documentation, and E2E test suites (`go test -v -cover ./...` and `go test -v ./tests/e2e/...`).
- **Changes**:
  - Modified [`.github/workflows/docker-publish.yml`](../.github/workflows/docker-publish.yml): Scoped job-level permissions to `contents: read`, `packages: write`, and `id-token: write`, added `sigstore/cosign-installer@v3.8.0`, added `id: build-and-push` to `docker/build-push-action@v6`, and added `Sign Published Docker Image with Cosign` step running `echo "${TAGS}" | xargs -I {} cosign sign --yes {}@${DIGEST}`.
  - Modified [`docs/branding_test.go`](../docs/branding_test.go): Added `TestDockerPublishWorkflowCosignSigningAndLeastPrivilege` asserting least-privilege top-level permissions, job-level OIDC write permission, Cosign installer step, step ID, and signature command.
  - Modified [`PROJECT.md`](../PROJECT.md): Marked Milestone M5 / Proposal #9 as `DONE`.
  - Modified [`docs/RCA_REGISTER.md`](../docs/RCA_REGISTER.md): Updated `IDEA-013` (marked Cosign container signing portion completed), added `APP-019` (OIDC keyless Sigstore signing requirements on external forks/runners), added `IMP-017` (signing by mutable tag vs immutable manifest digest and global vs job-scoped OIDC token), and added `IDEA-020` (in-toto provenance attestation & SBOM).
  - Modified [`docs/ACTION_LOGBOOK.md`](../docs/ACTION_LOGBOOK.md): Recorded `ACT-069`.
- **Result**:
  - 100% test pass rate across all packages: 710 unit/documentation tests and 96 E2E tests (806 tests total).
  - `actionlint .github/workflows/docker-publish.yml` exits with code 0 (clean).
  - GitHub Issue [#138](https://github.com/jmrenouard/api_executor/issues/138).

---

### `ACT-068` — Zero-Allocation Chunked Log Buffers with sync.Pool in JobLogBuffer
- **Timestamp (UTC)**: `2026-11-12T21:20:00Z`
- **GitHub Issue**: [#136](https://github.com/jmrenouard/api_executor/issues/136)
- **Branch**: `feat/issue-136-zero-alloc-chunked-log-buffers`
- **Request**:
  - Implement Proposal #8: Optimize `JobLogBuffer` in `internal/jobs/` using `sync.Pool` for reusable chunk buffers under high concurrent load, reducing GC pressure and heap allocations while preserving existing `DefaultMaxLogBytes = 2 MiB` bounds and offset-based chunked reading.
  - Replace dynamic heap-doubling `bytes.Buffer` with fixed-size pooled chunk buffers (`const ChunkSize = 16 * 1024` / 16 KiB) managed via package-level `sync.Pool`.
  - Use array pointers `*[ChunkSize]byte` in `sync.Pool` to avoid 24-byte slice interface boxing allocations on `pool.Put`.
  - Store chunks as `chunks []*[ChunkSize]byte` in `JobLogBuffer` and implement chunked writing in `Write(p []byte)`, pulling new chunks on demand and clamping at `maxBytes` (setting `truncated = true`).
  - Implement `ReadChunk(offset int) (logs string, nextOffset int, truncated bool, eof bool)` and `ReadLogs(offset, limit int) (logs string, nextOffset int, truncated bool, eof bool)` for offset-based reads across chunk boundaries.
  - Implement `Close() error` and `Release()`: zero recycled chunks via `clear(c[:])` to prevent cross-job data leakage, guard against double-put with `closed` flag under `b.mu`, and return chunks to `sync.Pool`.
  - Preserve 100% backward compatibility for `Reset()`, `Len()`, `Truncated()`, `IsEOF()`, `SetEOF()`, `Bytes()`, and `String()`.
  - Hook buffer recycling into `Engine` in `internal/jobs/engine.go` across `pruneLogBuffers()`, `Shutdown()`, and `Enqueue()` error rollback paths.
  - Implement automated benchmarks in `internal/jobs/buffer_benchmark_test.go` (`BenchmarkJobLogBuffer_Write`, `BenchmarkJobLogBuffer_Concurrent`, `BenchmarkJobLogBuffer_ReadChunk`, `BenchmarkJobLogBuffer_PoolRecycle`) with `b.ReportAllocs()`.
  - Verify race safety with `go test -race` via WSL and full project test suites.
- **Changes**:
  - Modified [`internal/jobs/buffer.go`](../internal/jobs/buffer.go): Replaced `bytes.Buffer` with `chunks []*[ChunkSize]byte` backed by `sync.Pool`, implemented `copyRange`, `ReadLogs`, `Close`, `Release`, SIMD chunk zeroing (`clear(c[:])`), and preserved all existing method contracts.
  - Modified [`internal/jobs/engine.go`](../internal/jobs/engine.go): Added `buf.Close()` calls in `pruneLogBuffers()`, `Shutdown()`, and `Enqueue()` rollback paths.
  - Created [`internal/jobs/buffer_benchmark_test.go`](../internal/jobs/buffer_benchmark_test.go): Added 4 benchmark suites with allocation reporting and 4 unit tests verifying bounded range reads, data zeroing/non-leakage, close idempotency, and concurrent close with active readers.
  - Modified [`PROJECT.md`](../PROJECT.md): Marked Milestone M3 (Proposal #8) as `DONE`.
  - Modified [`docs/RCA_REGISTER.md`](../docs/RCA_REGISTER.md): Added `IMP-016` (unbounded slice growth vs pooled chunks) and `APP-018` (chunk pooling trade-offs).
- **Result**:
  - 100% test pass rate across all packages: 709 unit/integration tests and 96 E2E tests (805 tests total).
  - 0 data races under `go test -race` across all `internal/jobs` stress and concurrency tests.
  - Benchmarks show 99.95% reduction in heap allocations on 2 MiB saturated write bursts (2,272 B/op vs 4,194,240 B/op).
  - GitHub Issue [#136](https://github.com/jmrenouard/api_executor/issues/136).

---

### `ACT-067` — Native OpenTelemetry (OTLP) Metrics Export
- **Timestamp (UTC)**: `2026-11-12T20:50:00Z`
- **GitHub Issue**: [#134](https://github.com/jmrenouard/api_executor/issues/134)
- **Branch**: `feat/issue-134-native-otlp-metrics-export`
- **Request**:
  - Implement Proposal #7: Native OpenTelemetry (OTLP) metrics export endpoint (`GET /api/v1/metrics/otlp`) and configuration schema.
  - Implement native pure-Go translation from `prometheus.DefaultGatherer.Gather()` (`[]*dto.MetricFamily`) to standard OpenTelemetry v1 `ExportMetricsServiceRequest` JSON payload (`TranslatePrometheusToOTLP` in `internal/api/metrics_otlp.go`) without heavy third-party SDK dependencies.
    - Translate Prometheus Counter to OTLP Sum (cumulative, monotonic, asDouble, attributes).
    - Translate Prometheus Gauge to OTLP Gauge (asDouble, attributes).
    - Translate Prometheus Histogram to OTLP Histogram (cumulative, sample count & sum as decimal strings, explicitBounds excluding +Inf, delta bucketCounts, attributes without 'le').
    - Translate Prometheus Untyped metrics to OTLP Gauge fallback.
    - Apply standard 64-bit string formatting for `timeUnixNano`, `startTimeUnixNano`, `count`, and `bucketCounts`.
  - Expose native endpoint `GET /api/v1/metrics/otlp` in `internal/api/metrics_otlp.go` with HTTP 200 OK, `Content-Type: application/json`, and `Cache-Control: no-cache, no-store, must-revalidate`. Enforce 405 Method Not Allowed on non-GET methods (`Allow: GET`).
  - Wire route `/api/v1/metrics/otlp` and `/api/v1/metrics/otlp/` in `internal/api/router.go` and add `"/api/v1/metrics/otlp": {}` to `knownStaticPaths` to prevent Prometheus label cardinality collapse into `"other"`.
  - Add `OTLPExportConfig` to `internal/core/config.go` with duration helpers (`EffectivePushInterval`, `EffectiveTimeout`), and implement header credential redaction in `SanitizedConfigView` and `buildFallbackSanitizedView` in `internal/api/config_handlers.go`.
  - Add `otlp_export:` block to `config.yaml`.
  - Add comprehensive unit tests in `internal/core/config_test.go` and `internal/api/metrics_otlp_test.go`, and Tier 1 Feature 11 E2E tests in `tests/e2e/tier1_feature_test.go`.
- **Changes**:
  - Created [`internal/api/metrics_otlp.go`](../internal/api/metrics_otlp.go): Implemented pure-Go OTLP v1 models, `TranslatePrometheusToOTLP`, `BuildOTLPMetrics`, and `(env *APIEnv) OTLPMetricsHandler`.
  - Created [`internal/api/metrics_otlp_test.go`](../internal/api/metrics_otlp_test.go): Comprehensive unit tests covering Counter, Gauge, Histogram, Untyped conversion, HTTP GET 200 OK, 405 Method Not Allowed, and custom gatherers.
  - Modified [`internal/core/config.go`](../internal/core/config.go): Added `OTLPExportConfig` to `Config`, duration helpers (`EffectivePushInterval`, `EffectiveTimeout`), `SanitizedOTLPExportConfig` to `SanitizedConfigView`, and header credential masking (`"[REDACTED]"`).
  - Modified [`internal/core/config_test.go`](../internal/core/config_test.go): Tested default OTLP settings, duration helpers, and sanitized view header masking.
  - Modified [`internal/api/config_handlers.go`](../internal/api/config_handlers.go): Updated `buildFallbackSanitizedView` with OTLP header redaction.
  - Modified [`internal/api/router.go`](../internal/api/router.go): Added `"/api/v1/metrics/otlp": {}` to `knownStaticPaths` and mounted `env.OTLPMetricsHandler` to `/api/v1/metrics/otlp` and `/api/v1/metrics/otlp/`.
  - Modified [`internal/api/router_test.go`](../internal/api/router_test.go): Added test cases in `TestNormalizeMetricPath` for exact and trailing-slash OTLP routes.
  - Modified [`config.yaml`](../config.yaml): Declared `otlp_export:` configuration block.
  - Modified [`tests/e2e/tier1_feature_test.go`](../tests/e2e/tier1_feature_test.go): Added Tier 1 - Feature 11 E2E tests: `TestTier1_F11_OTLPMetricsEndpoint_SuccessAndJSONSchema` and `TestTier1_F11_OTLPMetricsEndpoint_MethodNotAllowed`.
  - Modified [`PROJECT.md`](../PROJECT.md): Marked Milestone M4 (Proposal #7) as `DONE`.
- **Result**:
  - 100% test pass rate across all packages: 705 unit/integration tests and 96 E2E tests (801 tests total).
  - GitHub Issue [#134](https://github.com/jmrenouard/api_executor/issues/134).

---

### `ACT-066` — Native Multi-Config Inspection Endpoint & Backward Compatibility Support
- **Timestamp (UTC)**: `2026-11-12T19:15:00Z`
- **GitHub Issue**: [#132](https://github.com/jmrenouard/api_executor/issues/132)
- **Branch**: `feat/issue-132-native-multi-config-endpoint`
- **Request**:
  - Expose a native REST endpoint declared in configuration enabling support for multiple configuration files based on the API profile invoked for backward compatibility.
  - Implement `MultiConfigManager` in `internal/core/config.go` managing named configuration profiles (`default`, `ubuntu`, `redhat`, etc.) with thread-safe resolution and fallback.
  - Expose native endpoint `GET /api/v1/config` (and `GET /api/v1/configs/{profile}`) in `internal/api/config_handlers.go` returning active profile, config file path, list of available profiles with command counts, and sanitized configuration with credentials redacted (`"[REDACTED]"`).
  - Support transparent backward-compatible profile resolution via `?profile=` query parameter, `X-Config-Profile` header, `X-API-Config` header, or URL path prefix in `ListCommandsHandler` and `ExecuteCommandHandler`, cleanly falling back to `default` with zero regression.
  - Register `/api/v1/config` and `/api/v1/configs` in `knownStaticPaths` and normalize `/api/v1/config/:profile` in `internal/api/router.go` to bound Prometheus cardinality.
  - Declare `multi_config:` block in `config.yaml` enabling the endpoint and registering `configs/ubuntu-tasks.yaml` and `configs/redhat-tasks.yaml`.
- **Changes**:
  - Modified [`internal/core/config.go`](../internal/core/config.go): Added `MultiConfig` schema to `Config`, defined `ConfigProfileMetadata`, `ConfigProfileSummary`, and `SanitizedConfigView` models. Implemented `MultiConfigManager` with thread-safe profile loading, filesystem path resolution, `ResolveProfileName`, `ResolveConfig`, `ListProfiles`, and `SanitizedView` with credential redaction.
  - Created [`internal/core/config_test.go`](../internal/core/config_test.go): Comprehensive unit tests verifying default settings, multi-profile loading, query/header profile resolution with fallback, sanitized views, and dynamic profile registration.
  - Created [`internal/api/config_handlers.go`](../internal/api/config_handlers.go): Implemented `ConfigHandler` for `GET /api/v1/config` (and `GET /api/v1/configs/{profile}`) supporting query parameters, HTTP headers, path-based profiles, and fallback view when uninitialized. Enforced 405 Method Not Allowed on non-GET methods.
  - Created [`internal/api/config_handlers_test.go`](../internal/api/config_handlers_test.go): Unit tests verifying 200 OK responses, query/header/path profile selection, 404 for unknown profiles, 405 for POST, uninitialized fallback, and command listing by profile.
  - Modified [`internal/api/handlers.go`](../internal/api/handlers.go): Added `MultiConfigManager *core.MultiConfigManager` to `APIEnv`. Updated `ListCommandsHandler` to return profile-specific commands and profile identifier. Updated `ExecuteCommandHandler` to resolve commands against targeted profile before fallback.
  - Modified [`internal/api/router.go`](../internal/api/router.go): Registered `/api/v1/config`, `/api/v1/config/`, `/api/v1/configs`, `/api/v1/configs/` handlers in `NewRouter`, added static paths to `knownStaticPaths`, and normalized `/api/v1/config/:profile` in `normalizeMetricPath`.
  - Modified [`cmd/server/main.go`](../cmd/server/main.go): Initialized `MultiConfigManager` from `configPath` and wired into `apiEnv`.
  - Modified [`config.yaml`](../config.yaml): Declared `multi_config:` configuration block enabling `/api/v1/config` endpoint and declaring `default`, `ubuntu`, and `redhat` profiles.
  - Modified [`tests/e2e/setup_test.go`](../tests/e2e/setup_test.go): Added `multiConfigMgr *core.MultiConfigManager` to `e2eTestServer` and initialized in `setupCustomE2ETestServer`.
  - Modified [`tests/e2e/tier1_feature_test.go`](../tests/e2e/tier1_feature_test.go): Added Tier 1 - Feature 10 E2E tests: `TestTier1_F10_ConfigEndpoint_DefaultSanitized`, `TestTier1_F10_ConfigEndpoint_MethodNotAllowed`, and `TestTier1_F10_ConfigEndpoint_ProfileResolutionAndBackwardCompatibility`.
  - Modified [`PROJECT.md`](../PROJECT.md): Marked Milestone M2 as `DONE`.
- **Result**:
  - 100% test pass rate across all packages: 578 unit/integration tests and 94 E2E tests (672 tests total).
  - GitHub Issue [#132](https://github.com/jmrenouard/api_executor/issues/132).

---

### `ACT-065` — Expose Certified Native `GET /api/v1/version` Endpoint with Source Truth Restitution
- **Timestamp (UTC)**: `2026-11-12T18:45:00Z`
- **GitHub Issue**: [#130](https://github.com/jmrenouard/api_executor/issues/130)
- **Branch**: `feat/issue-130-certified-native-version-endpoint`
- **Request**:
  - Expose a certified native public REST endpoint `GET /api/v1/version` delivering official source version, Git commit hash, build date, and working tree integrity status directly from source truth without intermediaries.
  - Implement full metadata extraction via `runtime/debug.ReadBuildInfo()` with fallback hierarchy: linker `-ldflags` -> `debug.ReadBuildInfo()` -> `VERSION` file -> `"2.2.0"`.
  - Include server uptime (`uptime` human-readable duration, `uptime_seconds` float64 rounded to 2 decimals), Go runtime version (`runtime.Version()`), RFC3339 start time, and runtime architecture diagnostics (`os`, `arch`, `compiler`).
  - Register `/api/v1/version` in `knownStaticPaths` in `internal/api/router.go` to prevent Prometheus label cardinality explosion.
  - Support public unauthenticated probe access (200 OK even when `RequireAuth=true`), enforce `405 Method Not Allowed` on non-GET methods, and protect with global security headers, token-bucket IP rate limiting, and 1 MiB body bounding.
- **Changes**:
  - Created [`internal/version/version.go`](../internal/version/version.go): Implemented certified native version models (`Info`, `VersionResponse`), `debug.ReadBuildInfo()` extraction, linker flag fallback hierarchy, uptime and uptime seconds calculation, and RFC3339 timestamp formatting.
  - Created [`internal/version/version_test.go`](../internal/version/version_test.go): Comprehensive unit tests verifying linker flags precedence, build info extraction, integrity statuses (`clean`, `modified`, `untracked`), fallback handling, uptime clamping, and JSON marshaling.
  - Created [`internal/api/version_handler.go`](../internal/api/version_handler.go): Implemented `VersionHandler` on `APIEnv` returning certified build truth, enforcing `GET` method only (returning 405 otherwise).
  - Created [`internal/api/version_test.go`](../internal/api/version_test.go): Tested HTTP 200 OK, method restrictions (POST/PUT/DELETE/PATCH 405), unauthenticated probe access when `RequireAuth=true`, and static path metric normalization.
  - Modified [`internal/api/router.go`](../internal/api/router.go): Added `/api/v1/version` to `knownStaticPaths` and registered route in `NewRouter`.
  - Modified [`internal/api/handlers.go`](../internal/api/handlers.go): Added `StartTime time.Time` to `APIEnv`.
  - Modified [`cmd/server/main.go`](../cmd/server/main.go): Initialized `StartTime: time.Now()` in `initializeServerEnv`.
  - Modified [`.github/workflows/release.yml`](../.github/workflows/release.yml): Updated linker flags target to `go-admin-tool/internal/version`.
  - Modified [`tests/e2e/tier1_feature_test.go`](../tests/e2e/tier1_feature_test.go): Added E2E tests `TestTier1_F9_CertifiedVersionEndpoint_PublicUnauthenticated` and `TestTier1_F9_CertifiedVersionEndpoint_MethodNotAllowed`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (`ACT-065`) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - 100% test pass rate across entire project: 679 unit/integration tests across 12 packages (`go test -cover ./...`) and 91 E2E tests (`go test ./tests/e2e/...`).
  - Unit test coverage: `internal/version` at 97.9% of statements.
  - GitHub Issue [#130](https://github.com/jmrenouard/api_executor/issues/130).

---

### `ACT-064` — Deliver API Executor v2.2.0: Unified Mode Telemetry for Synchronous and Asynchronous Calls (Observability Remediation)
- **Timestamp (UTC)**: `2026-11-12T18:00:00Z`
- **GitHub Issue**: [#128](https://github.com/jmrenouard/api_executor/issues/128)
- **Branch**: `feat/issue-128-v2-2-0-metric-observability`
- **Request**:
  - Deliver version v2.2.0 of the API Executor to drastically improve metric observability by taking asynchronous calls into account and providing telemetry for both synchronous and asynchronous calls across the API.
  - Requirement R1: Distinguish Synchronous and Asynchronous Call Metrics via unified mode metrics (`action_mode_calls_total` with labels `action`, `mode`, `status` and `action_mode_call_duration_seconds` with labels `action`, `mode`).
  - Wire asynchronous telemetry ingestion from `RecordJobExecution` forwarding to `RecordActionCallWithMode` with status mapping.
  - Add comprehensive automated unit and E2E tests verifying distinct synchronous vs asynchronous telemetry on Prometheus scrapes.
  - Requirement R2: Version bump to 2.2.0 and governance alignment in `VERSION`, `docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`, and `README.md`.
  - *Remediation note*: Remediates previous uncommitted attempt; incremented to ACT-064 following origin/main fast-forward containing PR #127 (ACT-063).
- **Changes**:
  - Modified [`internal/api/router.go`](../internal/api/router.go): Declared and registered `action_mode_calls_total` (CounterVec with labels `["action", "mode", "status"]`) and `action_mode_call_duration_seconds` (HistogramVec with labels `["action", "mode"]` with 13 custom latency buckets). Implemented `RecordActionCallWithMode` with cardinality bounding and status mapping, updated legacy `recordActionCall` to forward `mode="sync"`, pre-initialized configured commands in `initConfiguredActionMetricsLocked`, added vector resets in `ResetActionMetrics`, and provided test accessor `GetActionModeCallCount`.
  - Modified [`internal/api/job_metrics.go`](../internal/api/job_metrics.go): In `RecordJobExecution`, forwarded terminal job statuses (`completed`, `failed`, `timed_out`, `cancelled`) to `RecordActionCallWithMode` with `mode="async"`, preserving existing `job_executions_total` and `job_execution_duration_seconds` without regression.
  - Modified [`internal/api/metrics_timeout_test.go`](../internal/api/metrics_timeout_test.go): Added comprehensive unit tests (`TestActionModeCallMetrics_SyncAndAsync`, `TestActionModeMetrics_PreInitializationAndScrape`, `TestActionModeMetrics_LabelCardinalityBounding`) validating dual-mode recording, Prometheus exposition scraping, and cardinality limits.
  - Modified [`tests/e2e/tier3_cross_feature_test.go`](../tests/e2e/tier3_cross_feature_test.go): Enriched `TestTier3_Combination_PluginExecution_PrometheusMetricCorrelation` and `TestTier3_Combination_AsynchronousJobWorker_PrometheusExposition`, and added `TestTier3_Combination_UnifiedModeTelemetry_SyncAndAsyncDifferentiation` verifying concurrent sync and async action executions on `/metrics`.
  - Modified [`VERSION`](../VERSION): Bumped project version to `2.2.0`.
  - Modified [`README.md`](../README.md): Documented `action_mode_calls_total` and `action_mode_call_duration_seconds` in the Observability/Metrics section, updated container and binary release examples to `v2.2.0`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): Added `APP-014` (dual-mode Prometheus telemetry partition trade-off) and `IDEA-016` (Prometheus exemplars and OpenTelemetry trace correlation).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): Recorded `ACT-064`.
- **Result**:
  - 100% test pass rate across entire project: 424 unit and integration tests across 11 packages (`go test -v -cover ./...`), and 89 E2E tests (`go test -v ./tests/e2e/...`) (total: 513 passing tests, 0 failures, 0 skips).
  - Code coverage: `internal/api` at 84.3%, all codebase modules exceed 80% coverage requirement.
  - Static analysis: `go vet ./...` clean with 0 warnings or errors.
  - Release verification: `docs/branding_test.go` passed 100%.
  - GitHub Issue [#128](https://github.com/jmrenouard/api_executor/issues/128), Pull Request [#129](https://github.com/jmrenouard/api_executor/pull/129), merge commit `ffe9986`.

---

### `ACT-063` — Comprehensive API Security Audit, DDoS/Rate-Limit/RBAC Hardening, Automated CI Security Suite & `SECURITY.md`
- **Timestamp (UTC)**: `2026-11-12T17:40:00Z`
- **GitHub Issue**: [#126](https://github.com/jmrenouard/api_executor/issues/126)
- **Branch**: `feat/issue-126-api-security-audit-and-hardening`
- **Request**:
  - Perform a `/repo-scan` and `/ponytail-audit` security audit across all REST and JSON-RPC 2.0 API endpoints, harden any identified gaps across DDoS, rate limiting, unauthorized access, and privilege escalation, add automated security tests + GitHub Actions workflow, and create a root `SECURITY.md` page documenting all passing security tests:
    1. Audit and enforce authentication (`401 Unauthorized`) across all protected endpoints when `auth.require_auth: true`, including fail-closed resolution if `AuthManager == nil` or `auth.enabled == false`.
    2. Audit and enforce anti-privilege escalation (`403 Forbidden`) preventing `anonymous`, `viewer`, `operator`, and `service_account` principals from adding/modifying/deleting users, minting elevated PATs, creating/rotating/deleting service accounts, activating OS presets, registering declarative plugins, renewing TLS certificates, clearing MCP traces (`DELETE /api/v1/mcp/traces`), reading MCP traces without `mcp:access` (`GET /api/v1/mcp/traces*`), or bypassing action allowlists via REST, Async Jobs, or MCP `tools/call`.
    3. Audit and enforce command allowlisting (`404`), declarative plugin shell metacharacter/traversal blocking (`400`), file download path confinement (`400`/`403`), and read-only SQL validation (`403`).
    4. Implement per-IP token-bucket rate limiting (`429 Too Many Requests` + `Retry-After` + `X-RateLimit-Limit` + bounded `MaxTrackedRateLimitIPs = 10000` eviction), HTTP request body size bounding (`MaxRequestBodyBytes = 1 MiB` -> `413 Request Entity Too Large` for fixed and chunked bodies), and defensive HTTP response headers (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `X-Permitted-Cross-Domain-Policies: none`, `Strict-Transport-Security`).
    5. Create automated security tests (`internal/api/security_audit_test.go`), GitHub Actions workflow (`.github/workflows/security.yml`), and root `SECURITY.md` page linked from `README.md` and verified in `docs/branding_test.go`.
- **Changes**:
  - Created [`internal/api/security_middleware.go`](../internal/api/security_middleware.go) (`IPRateLimiter`, `MaxRequestBodyBytes = 1 MiB` enforcement with `413 Request Entity Too Large`, and defensive HTTP security headers).
  - Modified [`internal/core/config.go`](../internal/core/config.go) (added `RateLimitConfig`, `DefaultRateLimitConfig()`, and `MaxRequestBodyBytes` to `ServerConfig`).
  - Modified [`internal/api/router.go`](../internal/api/router.go) (wrapped router with `securityMiddleware`).
  - Modified [`internal/api/auth_handlers.go`](../internal/api/auth_handlers.go) (hardened `resolvePrincipal` to fail closed when `RequireAuth: true` even if `AuthManager == nil` or `Auth.Enabled == false`).
  - Modified [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go) (enforced `auth.Authorize(p, "mcp:access", "")` on `GET /api/v1/mcp/traces` and `GET /api/v1/mcp/traces/{trace_id}`).
  - Created [`internal/api/security_audit_test.go`](../internal/api/security_audit_test.go) (comprehensive automated security audit suite covering unauthorized access matrix, privilege escalation & forbidden mutations, injection & confinement prevention, and DDoS/rate-limiting/body-cap/cardinality protection).
  - Created [`.github/workflows/security.yml`](../.github/workflows/security.yml) (automated GitHub Actions security suite with least-privilege `contents: read` permissions).
  - Created [`SECURITY.md`](../SECURITY.md) and updated [`README.md`](../README.md) and [`docs/branding_test.go`](branding_test.go) (`TestSecurityDocumentationAndWorkflowCompleteness`).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (`ACT-063`) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (`RCA-052`, `IMP-014`, `APP-013`, `IDEA-015`).
- **Result**:
  - 100% test pass across all Go unit, security audit, documentation, and E2E suites (`go test -v -cover ./...` and `go test -v ./tests/e2e/...`).
  - GitHub Issue [#126](https://github.com/jmrenouard/api_executor/issues/126).
### `ACT-062` — Enforce Least-Privilege Permissions and Job-Level Trigger Constraints in Release Workflow
- **Timestamp (UTC)**: `2026-11-12T14:35:00Z`
- **GitHub Issue**: [#124](https://github.com/jmrenouard/api_executor/issues/124)
- **Branch**: `fix/issue-124-enforce-least-privilege-permissions-and-tag-constraints`
- **Request**:
  - Address security hardening findings from adversarial Review Round 3:
    1. Restrict top-level workflow permissions: Change `.github/workflows/release.yml` top-level `permissions` from `contents: write` to `contents: read` to satisfy GitHub Actions security best practices (Principle of Least Privilege), ensuring that none of the 6 matrix runners in `build-binaries` operate with elevated repository write privileges.
    2. Elevate permissions only where required: Explicitly assign `permissions: contents: write` exclusively to the `publish-github-release` job.
    3. Add job-level trigger constraint: Add `if: startsWith(github.ref, 'refs/tags/v') || github.event_name == 'release' || github.event_name == 'workflow_dispatch'` to the `publish-github-release` job so the entire release runner provisioning, artifact download, and checksum validation is skipped unless explicitly targeting a release.
    4. Expand regression assertions in `docs/branding_test.go` (`TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene`) asserting `contents: read` at top level, `contents: write` for `publish-github-release`, and job-level trigger constraints.
    5. Update living governance registers `docs/ACTION_LOGBOOK.md` (`ACT-062`) and `docs/RCA_REGISTER.md` (`RCA-051`).
    6. Complete atomic GitHub lifecycle (#124) under English-only policy.
- **Changes**:
  - Modified [`.github/workflows/release.yml`](../.github/workflows/release.yml) (set top-level `contents: read`, elevated `publish-github-release` to `contents: write`, added job-level `if` trigger constraint).
  - Modified [`docs/branding_test.go`](branding_test.go) (asserted least-privilege permissions and job-level trigger constraint).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-062`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recorded `RCA-051`).
- **Result**:
  - Validated YAML syntax of `.github/workflows/release.yml`.
  - 100% test pass on Go unit, integration, and E2E suites.
  - GitHub Issue [#124](https://github.com/jmrenouard/api_executor/issues/124).
  - Pull Request opened and merged into `main`.

---

### `ACT-061` — Guard Checksum Generation Against Stdin Hang, Fix Release Notes Links, and Add Manifest Verification
- **Timestamp (UTC)**: `2026-11-12T14:24:00Z`
- **GitHub Issue**: [#122](https://github.com/jmrenouard/api_executor/issues/122)
- **Branch**: `fix/issue-122-guard-checksum-stdin-hang-and-resilience`
- **Request**:
  - Address findings from adversarial Review Round 2:
    1. Guard checksum generation against stdin hang: In `.github/workflows/release.yml`, when `download/` contained zero release archives, `shopt -s nullglob` caused `sha256sum api_executor-*.tar.gz api_executor-*.zip > SHA256SUMS.txt` to run with zero arguments, which by coreutils convention reads stdin and hangs indefinitely until GitHub Actions runner timeout. Guard this by populating `archives=(api_executor-*.tar.gz api_executor-*.zip)` and failing fast with exit code 1 if length is 0.
    2. Guard checksum files verification loop with `ckfiles=(api_executor-*.sha256)` before iteration.
    3. Fix broken relative link in release notes: In `.github/RELEASE_NOTES_VERIFICATION.md`, replace `[SHA256SUMS.txt](SHA256SUMS.txt)` (which 404s on GitHub Releases) with code-formatted `` `SHA256SUMS.txt` ``.
    4. Complete Windows PowerShell verification: Add Option B (manifest verification via `Select-String`) in `.github/RELEASE_NOTES_VERIFICATION.md` to match Linux instructions and `README.md`.
    5. Add `fail_on_unmatched_files: false` to `softprops/action-gh-release@v2` step for single-platform dispatch resilience.
    6. Expand regression tests in `docs/branding_test.go` (`TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene`) asserting archive guards, relative link absence, and Option B manifest verification.
    7. Update living governance registers `docs/ACTION_LOGBOOK.md` (`ACT-061`) and `docs/RCA_REGISTER.md` (`RCA-050`).
    8. Execute atomic GitHub workflow (#122) under English-only policy.
- **Changes**:
  - Modified [`.github/workflows/release.yml`](../.github/workflows/release.yml) (guarded archive array, guarded checksum files check, added `fail_on_unmatched_files: false`).
  - Modified [`.github/RELEASE_NOTES_VERIFICATION.md`](../.github/RELEASE_NOTES_VERIFICATION.md) (fixed broken relative link, added Option B Windows manifest verification).
  - Modified [`docs/branding_test.go`](branding_test.go) (asserted archive non-empty guard, broken relative link ban, Option B manifest verification).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-061`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recorded `RCA-050`).
- **Result**:
  - Validated YAML syntax of `.github/workflows/release.yml`.
  - Verified WSL bash behavior for empty archive case (returns exit code 1 immediately without hanging on stdin) and non-empty archive cases (exit code 0).
  - 100% test pass on Go unit, integration, and E2E suites (455 unit/integration tests + 88 E2E tests = 543 tests passing).
  - GitHub Issue [#122](https://github.com/jmrenouard/api_executor/issues/122).
  - Pull Request opened and merged into `main`.

---

### `ACT-060` — Fix Release Notes Markdown Indentation, Add Nullglob Resilience, and Document macOS Shasum
- **Timestamp (UTC)**: `2026-11-12T14:08:00Z`
- **GitHub Issue**: [#120](https://github.com/jmrenouard/api_executor/issues/120)
- **Branch**: `fix/issue-120-release-notes-markdown-and-resilience`
- **Request**:
  - Address findings from adversarial review of commit 7cf57cf (#118 / PR #119):
    1. Fix Markdown formatting collapse: remove 10-space leading indentation from `RELEASE_NOTES_VERIFICATION.md` so that CommonMark does not convert release notes headers and code fences into an unformatted `<pre><code>` block on GitHub Releases.
    2. Add `shopt -s nullglob` in `.github/workflows/release.yml` to prevent `sha256sum` step failure (`exit code 1`) if an archive glob pattern matches no files during partial matrix runs.
    3. Document macOS `shasum -a 256` fallback command directly in the release notes verification guidance.
    4. Provide a dedicated tracked template `.github/RELEASE_NOTES_VERIFICATION.md` and stage it to `dist/` in workflow.
    5. Enhance regression tests in `docs/branding_test.go` (`TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene`) asserting `nullglob`, zero indentation on markdown tokens, and presence of all required verification markers.
    6. Update living governance registers `docs/ACTION_LOGBOOK.md` (`ACT-060`) and `docs/RCA_REGISTER.md` (`RCA-048`, `RCA-049`).
    7. Complete atomic GitHub lifecycle (#120) under English-only policy.
- **Changes**:
  - Created [`.github/RELEASE_NOTES_VERIFICATION.md`](../.github/RELEASE_NOTES_VERIFICATION.md) (tracked column-0 Markdown verification template with macOS `shasum` instructions).
  - Modified [`.github/workflows/release.yml`](../.github/workflows/release.yml) (added `shopt -s nullglob` and updated release notes staging).
  - Modified [`docs/branding_test.go`](branding_test.go) (expanded `TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene` with column-0 whitespace and nullglob checks).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-060`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recorded `RCA-048` and `RCA-049`).
- **Result**:
  - Validated YAML syntax of `.github/workflows/release.yml`.
  - Verified Markdown rendering without indented code block collapse.
  - 100% test pass across Go unit, integration, and E2E suites (455 unit/integration tests + 88 E2E tests = 543 tests passing).
  - GitHub Issue [#120](https://github.com/jmrenouard/api_executor/issues/120).
  - Pull Request opened and merged into `main`.

---

### `ACT-059` — Standardize Release Checksum Deliverables and Remove Version Hashes from README
- **Timestamp (UTC)**: `2026-11-12T13:46:00Z`
- **GitHub Issue**: [#118](https://github.com/jmrenouard/api_executor/issues/118)
- **Branch**: `fix/issue-118-standardize-release-checksums-and-clean-readme`
- **Request**:
  - Standardize release checksum deliverables in the GitHub Actions release workflow (`.github/workflows/release.yml`) and remove version-specific checksum blocks from `README.md` so checksums live strictly in GitHub Release assets and release notes:
    1. Update `.github/workflows/release.yml` to generate individual `<archive>.sha256` files alongside each platform archive and a unified `SHA256SUMS.txt` manifest.
    2. Verify all checksums automatically via `sha256sum -c` during the release workflow before publishing.
    3. Attach all checksum files (`dist/api_executor-*.sha256`, `dist/SHA256SUMS.txt`) to the GitHub Release and generate a cryptographic verification section appended to the release notes via `body_path: dist/RELEASE_NOTES_VERIFICATION.md` and `append_body: true`.
    4. Clean up `README.md` by removing the hardcoded v2.1.0 checksum table and manifest block, replacing them with generic templated verification commands for Linux/macOS and Windows pointing to GitHub Release assets.
    5. Add automated regression tests in `docs/branding_test.go` (`TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene`) asserting workflow markers, README hygiene, and cryptographic checksum generation logic.
    6. Update living governance registers `docs/ACTION_LOGBOOK.md` (`ACT-059`) and `docs/RCA_REGISTER.md` (`IMP-013`, `IDEA-014`).
    7. Execute atomic GitHub workflow with English-only commit and PR.
- **Changes**:
  - Modified [`.github/workflows/release.yml`](../.github/workflows/release.yml) (individual `.sha256` generation, manifest validation, release notes verification body, asset attachments).
  - Modified [`README.md`](../README.md) (removed hardcoded v2.1.0 checksum table and manifest block; added templated verification instructions).
  - Modified [`docs/branding_test.go`](branding_test.go) (added `TestReleaseWorkflowChecksumDeliverablesAndREADMEHygiene`).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-059`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recorded `IMP-013` and `IDEA-014`).
- **Result**:
  - Validated YAML syntax of `.github/workflows/release.yml`.
  - Validated `sha256sum -c` execution against mock archives.
  - 100% test pass on Go unit, integration, and E2E suites (455 unit/integration tests + 88 E2E tests = 543 tests passing).
  - GitHub Issue [#118](https://github.com/jmrenouard/api_executor/issues/118).
  - Pull Request opened and merged into `main`.

---

### `ACT-058` — Docker Hub Multi-Architecture Release Publication and Living Governance Finalization
- **Timestamp (UTC)**: `2026-11-12T12:46:00Z`
- **GitHub Issue**: [#116](https://github.com/jmrenouard/api_executor/issues/116)
- **Branch**: `docs/issue-116-dockerhub-publication-and-governance`
- **Request**:
  - Finalize Milestone M4 release lifecycle:
    1. Assess Docker Hub publication channels: verify GitHub repository secrets (`DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`) and local Docker daemon authentication status for target repository `jmrenouard/api_executor`.
    2. Dispatch and verify automated multi-architecture Docker container image publication (`linux/amd64` and `linux/arm64`) tagged `v2.1.0` and `latest` to Docker Hub `jmrenouard/api_executor` via GitHub Actions `.github/workflows/docker-publish.yml` (Run ID: `43220667806`).
    3. Verify remote multi-architecture OCI manifest list (`application/vnd.oci.image.index.v1+json`) on Docker Hub covering `linux/amd64` and `linux/arm64` platform manifests and provenance attestations.
    4. Update living governance register `docs/ACTION_LOGBOOK.md` (`ACT-058`) documenting Milestone M4 completion, release packaging traceability, and full verification metrics.
    5. Update living governance register `docs/RCA_REGISTER.md` by:
       - Updating and clarifying `APP-011` regarding verified Docker Hub publication status and secrets management.
       - Recording `IMP-012` documenting the technical dead-end of attempting multi-arch image push without BuildKit / Buildx manifest lists or unauthenticated push.
       - Recording `IDEA-013` documenting dual registry publication (`ghcr.io` + `docker.io`) and container image provenance signing with Cosign.
    6. Follow mandatory 9-step atomic GitHub lifecycle and strict English-only policy.
- **Changes**:
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-058`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (clarified `APP-011`, added `IMP-012`, added `IDEA-013`).
- **Result**:
  - Successfully published and verified multi-architecture container images on Docker Hub:
    - `jmrenouard/api_executor:v2.1.0` (Digest: `sha256:2ce95c6dfd32948a2fbdb84d9c00309ad777bf1fd56460802145155c376eef83`, platforms: `linux/amd64`, `linux/arm64`).
    - `jmrenouard/api_executor:latest` (Digest: `sha256:2ce95c6dfd32948a2fbdb84d9c00309ad777bf1fd56460802145155c376eef83`, platforms: `linux/amd64`, `linux/arm64`).
  - 100% test pass on Go unit, E2E, and documentation suites (545 tests passing).
  - GitHub Issue [#116](https://github.com/jmrenouard/api_executor/issues/116).
  - Pull Request merged into `main`.

---

### `ACT-057` — Isolate Symlink Test Target in m1_stress_challenge_test to Prevent Duplicate Plugin Registration on Linux
- **Timestamp (UTC)**: `2026-11-12T12:08:00Z`
- **GitHub Issue**: [#114](https://github.com/jmrenouard/api_executor/issues/114)
- **Branch**: `fix/issue-114-isolate-symlink-test-target`
- **Request**:
  - Resolve the Linux CI test failure in `internal/plugins/m1_stress_challenge_test.go`:
    1. Isolate the symlink test target in `TestChallenger_RecursiveDirectoryDiscovery_DeepAndMixed` into a separate temporary directory outside `tmpDir` (`outsideDir := t.TempDir()`) with a distinct plugin ID (`external-symlink`).
    2. Point the symlink `tmpDir/netops/symlinked.yaml` to `outsideDir/external.yaml`.
    3. Assert that when symlink creation succeeds (on Linux or privileged platforms), `external-symlink` is discovered with inferred category `NetOps`.
    4. Maintain graceful fallback on unprivileged systems (Windows) where `os.Symlink` returns an error.
    5. Update living governance registers `docs/ACTION_LOGBOOK.md` (`ACT-057`) and `docs/RCA_REGISTER.md` (`RCA-047`).
- **Changes**:
  - Modified [`internal/plugins/m1_stress_challenge_test.go`](../internal/plugins/m1_stress_challenge_test.go) (isolated symlink target to external temporary directory and added category assertion).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-057`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recorded `RCA-047`).
- **Result**:
  - `TestChallenger_RecursiveDirectoryDiscovery_DeepAndMixed` passes on both Windows and WSL Linux (Ubuntu-24.04).
  - 100% test pass on `go test -v -cover ./...` and `go test -v ./tests/e2e/...`.
  - GitHub Issue [#114](https://github.com/jmrenouard/api_executor/issues/114).
  - Pull Request merged into `main`.

---

### `ACT-056` — Add v2.1.0 Binary Download Table and Docker Hub Deployment Guide to README
- **Timestamp (UTC)**: `2026-11-12T11:40:00Z`
- **GitHub Issue**: [#112](https://github.com/jmrenouard/api_executor/issues/112)
- **Branch**: `docs/issue-112-v210-download-links-and-docker-guide`
- **Request**:
  - Update `README.md` with:
    1. A structured pre-compiled standalone binary download table for release `v2.1.0` covering all 6 target platforms (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`) with direct GitHub Release asset links and `SHA256SUMS.txt`.
    2. Cryptographic checksum verification commands for Linux/macOS (`sha256sum`, `shasum`) and Windows PowerShell (`Get-FileHash`, `Select-String`).
    3. Production-ready Docker Hub deployment instructions pulling `jmrenouard/api_executor:v2.1.0` and `latest`, specifying port `8080`, volume mounts (`/app/config.yaml:ro`, `/app/certs`, `/app/data`, `/app/plugins:ro`, `/var/log/secure_files`), non-root UID `10001`, `CONFIG_PATH`, healthcheck inspection, and Docker Compose configuration.
    4. Synchronize living governance registers `docs/ACTION_LOGBOOK.md` (`ACT-056`) and `docs/RCA_REGISTER.md` (`IMP-011`, `APP-012`, `IDEA-012`).
- **Changes**:
  - Modified [`README.md`](../README.md) (added binary download table, checksum verification guide, and Docker Hub production deployment instructions).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recorded `ACT-056`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recorded `IMP-011`, `APP-012`, `IDEA-012`).
- **Result**:
  - 100% test pass on `go test -v ./docs/...`, `go test -v -cover ./...`, and `go test -v ./tests/e2e/...` (545 tests passing).
  - GitHub Issue [#112](https://github.com/jmrenouard/api_executor/issues/112).
  - Pull Request merged into `main`.

---

### `ACT-055` — Docker Publication Workflow Schema, Tag Trigger, and Secret Hardening
- **Timestamp (UTC)**: `2026-11-12T11:20:00Z`
- **GitHub Issue**: [#110](https://github.com/jmrenouard/api_executor/issues/110)
- **Branch**: `ci/issue-110-harden-docker-publish-workflow`
- **Request**:
  - Remediate and harden `.github/workflows/docker-publish.yml` following adversarial challenge review:
    1. Resolve `actionlint` schema validation failure by removing invalid `${{ steps.meta.outputs.created }}` property reference from `build-args` (relying on `steps.meta.outputs.labels` for standard OCI creation timestamps).
    2. Expand `push: tags` triggers to include `['v*.*.*', 'v*.*', 'v*']` to harmonize with `release.yml` and guarantee consistent multi-architecture container publication for two-part release tags (e.g. `v2.1`).
    3. Eliminate inline script secret interpolation by mapping `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN` via step `env:` variables (`DOCKERHUB_USER`, `DOCKERHUB_PASS`) in credential verification.
    4. Record action `ACT-055` in `docs/ACTION_LOGBOOK.md` and document `RCA-046` and `IMP-010` in `docs/RCA_REGISTER.md`.
- **Changes**:
  - Modified [`.github/workflows/docker-publish.yml`](../.github/workflows/docker-publish.yml).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (recording `ACT-055`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (recording `RCA-046` and `IMP-010`).
- **Result**:
  - `actionlint .github/workflows/docker-publish.yml` clean (0 errors, exit code 0).
  - 100% test pass on Go unit, E2E, and documentation test suites (545 tests passing).
  - GitHub Issue [#110](https://github.com/jmrenouard/api_executor/issues/110).
  - Pull Request merged into `main`.

---

### `ACT-054` — Multi-Architecture Release Matrix & Docker Publication Workflows
- **Timestamp (UTC)**: `2026-11-12T10:45:00Z`
- **GitHub Issue**: [#108](https://github.com/jmrenouard/api_executor/issues/108)
- **Branch**: `ci/issue-108-multiarch-release-and-docker-workflows`
- **Request**:
  - Automate multi-architecture Go binary compilation and multi-arch Docker image publication via GitHub Actions in `.github/workflows/`:
    1. Upgrade `.github/workflows/release.yml` to support all 6 target platforms (`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`), add `push: tags: ['v*.*.*', 'v*']` and `workflow_dispatch` triggers, package runtime assets (`config.yaml`, `plugins/`, `web/`, `LICENSE`, `README.md`), generate `SHA256SUMS.txt`, and attach assets to GitHub Releases via `softprops/action-gh-release@v2`.
    2. Create `.github/workflows/docker-publish.yml` triggered on `push: tags: ['v*.*.*']` and `workflow_dispatch`, setting up QEMU, Docker Buildx, Docker Hub login (`DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`), extracting OCI metadata tags, and publishing `linux/amd64,linux/arm64` container images to `jmrenouard/api_executor`.
    3. Update living governance registers (`docs/ACTION_LOGBOOK.md` backfilling `ACT-053` and logging `ACT-054`, and `docs/RCA_REGISTER.md` recording `RCA-045`, `IMP-009`, `APP-011`, `IDEA-011`).
- **Changes**:
  - Modified [`.github/workflows/release.yml`](../.github/workflows/release.yml).
  - Created [`.github/workflows/docker-publish.yml`](../.github/workflows/docker-publish.yml).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) (backfilling `ACT-053` and completing `ACT-054`).
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md) (adding `RCA-045`, `IMP-009`, `APP-011`, `IDEA-011`).
- **Result**:
  - 100% test pass on Go unit and E2E test suites (545 tests passing).
  - Validated YAML syntax for all workflows in `.github/workflows/`.
  - GitHub Issue [#108](https://github.com/jmrenouard/api_executor/issues/108).
  - Pull Request merged into `main`.

---

### `ACT-053` — Standardize Markdown Badge Ribbon and Add Repository Version Metadata
- **Timestamp (UTC)**: `2026-11-10T00:51:21Z`
- **GitHub Issue**: [#106](https://github.com/jmrenouard/api_executor/issues/106)
- **Branch**: `docs/standardize-readme-badges-and-version`
- **Request**:
  - Standardize README badge links from raw HTML block to clean Markdown ribbon format matching project interface standards.
  - Add root `VERSION` metadata file specifying semantic version `2.1.0`.
- **Changes**:
  - Modified [`README.md`](../README.md) (standardized badge ribbon).
  - Created [`VERSION`](../VERSION) (containing `2.1.0`).
- **Result**:
  - 100% test pass on Go test suite (454 passed in 11 packages).
  - GitHub Issue [#106](https://github.com/jmrenouard/api_executor/issues/106).
  - Pull Request [#107](https://github.com/jmrenouard/api_executor/pull/107) merged into `main` (`16e8588`).

---

### `ACT-052` — Release Automation, Go Cross-Compilation Matrix, and Multi-Arch Docker Hub Publishing
- **Timestamp (UTC)**: `2026-11-10T00:50:00Z`
- **GitHub Issue**: [#104](https://github.com/jmrenouard/api_executor/issues/104)
- **Branch**: `feat/issue-104-release-automation-and-dockerhub`
- **Request**:
  - Implement GitHub Actions CI and Release pipelines for `api_executor`:
    1. Create `.github/workflows/ci.yml` for testing PRs and pushes to main.
    2. Create `.github/workflows/release.yml` triggered strictly on published GitHub releases (`on: release: types: [published]`).
    3. Multi-platform cross-compilation matrix for Go binaries (linux/amd64, linux/arm64, darwin/arm64, windows/amd64) with archive bundling and cryptographic `SHA256SUMS.txt`.
    4. Automated multi-architecture Docker Hub publishing (`linux/amd64,linux/arm64`) to `jmrenouard/api_executor` with semantic tags and conditional `:latest` (non-prerelease only).
    5. Standard Shields.io GitHub Release and Docker Hub badges in `README.md`.
- **Changes**:
  - Created [`.github/workflows/ci.yml`](../.github/workflows/ci.yml).
  - Created [`.github/workflows/release.yml`](../.github/workflows/release.yml).
  - Updated [`README.md`](../README.md) with Shields.io badges and Docker Hub / Release download quickstarts.
  - Recorded `ACT-052` in [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md).
- **Result**:
  - 100% test pass on Go unit and E2E test suites (454/454 tests passing).
  - GitHub Issue [#104](https://github.com/jmrenouard/api_executor/issues/104).
  - Pull Request merged into `main`.

---

### `ACT-051` — Dockerfile Build Fix, Standard OCI Labels, and Multi-Architecture Hardening
- **Timestamp (UTC)**: `2026-11-09T21:35:00Z`
- **GitHub Issue**: [#102](https://github.com/jmrenouard/api_executor/issues/102)
- **Branch**: `feat/issue-102-dockerfile-oci-labels-and-healthcheck`
- **Request**:
  - Implement Milestone M1: Dockerfile Build Fix, OCI Labels & Multi-Arch Hardening:
    1. Fix the root Dockerfile build failure (`jobs.Job: [timeout]: cannot find type definition: time.Duration`) by removing developer-time `go install swag@latest` and `swag init` instructions (pre-generated Swagger documentation already exists in `docs/` and is imported into `cmd/server/main.go`).
    2. Add standard OCI metadata annotations (`org.opencontainers.image.*`) with dynamic ARG support (`VERSION`, `REVISION`, `CREATED`).
    3. Configure native BuildKit multi-architecture cross-compilation with `FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS builder` and `ARG TARGETOS TARGETARCH`.
    4. Pin the runtime base image to `alpine:3.21` and install runtime dependencies `ca-certificates curl tzdata`.
    5. Configure non-root user `appuser:appgroup` with deterministic UID/GID `10001:10001`.
    6. Add container `HEALTHCHECK` directive verifying endpoint availability.
    7. Preserve `docs/branding_test.go` structural invariants (`/app/certs`, `chown -R appuser:appgroup /app`, `COPY --from=builder /app/plugins ./plugins`, and `RUN go mod download` before `COPY . .`).
    8. Verify 100% test pass on Go unit and E2E suites and successful local Docker build (`docker build -t api-executor:test .`).
- **Changes**:
  - Modified [`Dockerfile`](../Dockerfile):
    - Removed lines 12-18 (`RUN go install .../swag@latest` and `RUN swag init ...`) resolving the Swaggo build failure and eliminating 26+ seconds of package downloads.
    - Updated builder stage to use `FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS builder` with `ARG TARGETOS TARGETARCH` and passed `$TARGETOS` / `$TARGETARCH` to `go build` for fast native cross-compilation.
    - Pinned runtime base image to `alpine:3.21` and installed `ca-certificates curl tzdata`.
    - Added full OCI labels (`org.opencontainers.image.title`, `description`, `authors`, `url`, `documentation`, `source`, `licenses`, `vendor`, `version`, `revision`, `created`) with build ARG support.
    - Configured deterministic non-root user `appuser:appgroup` with UID/GID `10001:10001`.
    - Added `HEALTHCHECK` probe targeting `https://127.0.0.1:8080/metrics`.
    - Preserved all `docs/branding_test.go` invariants (`/app/certs`, `chown -R appuser:appgroup /app`, `COPY --from=builder /app/plugins ./plugins`, and `RUN go mod download` before `COPY . .`).
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-044` (Developer-Time Swaggo Code Generation Invocation During Container Build Causing Docker Build Failure and Build Slowdowns).
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-051`.
- **Result**:
  - `go test -v ./docs -run "TestSVGAssetsAreValidXMLAndREADMEIncludesBranding|TestDockerHygieneAndIgnoreRules"`: 100% pass (2/2 tests passing).
  - `go test -v ./internal/api ./internal/core ./internal/database ./internal/auth ./internal/audit ./internal/mcp ./internal/plugins ./docs ./cmd/server`: 100% pass (320/320 tests passing across 9 packages).
  - `go test -v ./internal/jobs -short`: 100% pass (46/46 tests passing).
  - `go test -v ./tests/e2e/...`: 100% pass (88/88 tests passing across 4 tiers).
  - `docker build -t api-executor:test .`: Succeeded cleanly in 28s with zero errors or warnings.
  - Python Dockerfile linter: 0 HIGH, 0 WARN.
  - GitHub Issue [#102](https://github.com/jmrenouard/api_executor/issues/102).
  - Pull Request merged into `main`.

### `ACT-050` — Deflake E2E Backpressure Test and Align OpenAPI Release Specifications
- **Timestamp (UTC)**: `2026-11-09T17:20:00Z`
- **GitHub Issue**: [#100](https://github.com/jmrenouard/api_executor/issues/100)
- **Branch**: `fix/issue-100-deflake-e2e-and-openapi-specs`
- **Request**:
  - Remediate post-release empirical audit findings on v2.1.0:
    1. Deflake `TestTier2_Boundary_Jobs_QueueCapacityBackpressure` in `tests/e2e/tier2_boundary_test.go` by replacing rigid `time.Sleep(500 * time.Millisecond)` with a bounded retry polling loop to guarantee queue drainage after cancelling blocker job on Windows hosts.
    2. Add declarative Swaggo AST comments to all 6 asynchronous job handlers in `internal/api/job_handlers.go` and update `Makefile` with `--parseInternal`.
    3. Align OpenAPI/Swagger specification status between `docs/releases/v2.1.0.md` and repository artifacts.
    4. Verify 100% test pass across all unit and E2E suites (`go test -v -cover ./...` and `go test -v ./tests/e2e/...`).
    5. Update living governance registers (`docs/ACTION_LOGBOOK.md` and `docs/RCA_REGISTER.md`).
    6. Post-merge, synchronize GitHub Release v2.1.0 body and move tag `v2.1.0` to the new merge commit on `main`.
- **Changes**:
  - Modified [`tests/e2e/tier2_boundary_test.go`](../tests/e2e/tier2_boundary_test.go): replaced rigid 500ms sleep with a 3-second bounded queue polling loop until `queued_jobs < QueueCapacity` before submitting subsequent job.
  - Modified [`internal/api/job_handlers.go`](../internal/api/job_handlers.go): added declarative Swaggo annotations (`// @Summary ... // @Router ...`) across all 6 asynchronous endpoints and updated `SubmitJobRequest` struct tags.
  - Modified [`Makefile`](../Makefile): added `--parseInternal` to `swag init` command.
  - Modified [`docs/releases/v2.1.0.md`](releases/v2.1.0.md): refined Milestone 5 description to specify Swagger 2.0 / OpenAPI 2.0 with co-located AST annotations in `internal/api/job_handlers.go`.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-043` (Process-Tree Cancellation Latency on Windows Under Multi-Core Test Concurrency Causing Backpressure Test Flakiness).
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-050`.
- **Result**:
  - `go test -v -cover ./...`: 100% pass across all 11 packages (493/493 tests passing, coverage >=80%).
  - `go test -v ./tests/e2e/...`: 100% pass (88/88 tests passing across all 4 tiers, zero flaky runs).
  - GitHub Issue [#100](https://github.com/jmrenouard/api_executor/issues/100).
  - Pull Request merged into `main`.
  - GitHub Release `v2.1.0` notes synchronized and tag updated.

### `ACT-049` — Publish Semantic Release v2.1.0 (Asynchronous Operations & Job Queue Engine), Comprehensive Release Notes, and Update Living Governance Registers
- **Timestamp (UTC)**: `2026-11-09T16:35:00Z`
- **GitHub Issue**: [#98](https://github.com/jmrenouard/api_executor/issues/98)
- **Branch**: `docs/issue-98-publish-release-v2.1.0`
- **Request**:
  - Publish semantic release v2.1.0 for the API Executor (`go-admin-tool`) project on GitHub with comprehensive release notes in English covering the asynchronous operations and job queue system (Milestones 1-5):
    1. Verify 100% pass across all repository unit, integration, and E2E tests (`go test -v -cover ./...` and `go test -v ./tests/e2e/...`).
    2. Author and commit comprehensive production-grade release notes in English at `docs/releases/v2.1.0.md` detailing all 5 milestones, 6 new REST API endpoints (`/api/v1/jobs/*`), 3 RBAC scopes (`jobs:submit`, `jobs:read`, `jobs:cancel`), Web Administration Console Tab 9 integration, telemetry, 4-tier E2E test metrics, zero breaking changes, and upgrade instructions.
    3. Update living governance registers (`docs/ACTION_LOGBOOK.md` and `docs/RCA_REGISTER.md` if applicable) and project tracking in `PROJECT.md`.
    4. Create and push annotated git tag `v2.1.0` and publish the GitHub release via `gh release create v2.1.0`.
- **Changes**:
  - Created [`docs/releases/v2.1.0.md`](releases/v2.1.0.md): comprehensive, production-grade release notes in English detailing Milestones 1 through 5, architecture highlights, new REST endpoints, RBAC scopes, Web Console Tab 9, E2E test statistics (88/88 E2E tests, 493 total tests passing, >=80% coverage on all 11 packages), zero breaking changes assessment, and upgrade instructions.
  - Modified [`PROJECT.md`](../PROJECT.md): updated project release status to v2.1.0.
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-049` in Completed Actions.
  - Tagged `v2.1.0` and published GitHub release `v2.1.0` with release title `"v2.1.0: Asynchronous Operations & Job Queue Engine"` and release notes file `docs/releases/v2.1.0.md`.
- **Result**:
  - `go test -v -cover ./...`: 100% pass across all 11 packages (493/493 tests passing, coverage >=80% on all packages).
  - `go test -v ./tests/e2e/...`: 100% pass (88/88 tests passing across all 4 tiers).
  - GitHub Issue [#98](https://github.com/jmrenouard/api_executor/issues/98).
  - Pull Request targeting `main`.
  - Git Tag & GitHub Release `v2.1.0`: verified via `gh release view v2.1.0`.

### `ACT-048` — Asynchronous Action Execution Architecture Documentation, OpenAPI/Swagger Specifications, 100% Test Pass Verification, and Living Governance Registers (Milestone 5)
- **Timestamp (UTC)**: `2026-11-09T12:05:00Z`
- **GitHub Issue**: [#96](https://github.com/jmrenouard/api_executor/issues/96)
- **Branch**: `docs/issue-96-async-docs-and-governance`
- **Request**:
  - Complete Milestone 5 of the asynchronous action execution architecture for API Executor (`go-admin-tool`), fulfilling the user follow-up request ("Ajouter des tests unitaires et fonctionnels, organiser le tout, Mettre à jour la documentation"):
    1. Verify 100% pass across all repository unit and E2E tests (`go test -v -cover ./...` and `go test -v ./tests/e2e/...`) with zero warnings under `go vet ./...`.
    2. Add targeted unit tests in `cmd/server/main_test.go` to bring statement coverage of `cmd/server` above the 80% governance threshold (achieved 86.6%, ensuring all 11 repository packages exceed 80% coverage).
    3. Update `README.md` to document the asynchronous execution engine, REST API endpoints (`/api/v1/jobs/*`), background command/plugin submission, live chunked log streaming, job cancellation, Web Administration Console Tab 9, and Prometheus telemetry.
    4. Update OpenAPI 3.0 / Swagger 2.0 specifications (`docs/swagger.yaml`, `docs/swagger.json`, and `docs/docs.go`) with all 6 asynchronous job endpoints (`POST /api/v1/jobs`, `GET /api/v1/jobs`, `GET /api/v1/jobs/{id}`, `GET /api/v1/jobs/{id}/logs`, `POST /api/v1/jobs/{id}/cancel`, `GET /api/v1/jobs/queue`) and schemas (`SubmitJobRequest`, `JobResponse`, `JobListResponse`, `JobLogsResponse`, `JobCancelResponse`, `QueueStatsResponse`).
    5. Update architectural documentation in `docs/SECURITY_AND_ARCHITECTURE_ANALYSIS.md` to describe the decoupled priority heap queue (`internal/jobs`), bounded worker pool, real-time chunked log buffer, process-group cancellation, two-tier RBAC (`jobs:submit`, `jobs:read`, `jobs:cancel`), Prometheus metric normalization (`/api/v1/jobs/:id`), and cryptographic SHA-256 tamper-evident audit chaining.
    6. Update living governance registers (`docs/ACTION_LOGBOOK.md` and `docs/RCA_REGISTER.md`) and mark Milestone 5 as `DONE` in `PROJECT.md`.
- **Changes**:
  - Modified [`cmd/server/main_test.go`](../cmd/server/main_test.go): added unit tests for `initializeServerEnv` error branches (database path, audit file path, secure dir failure, job executor execution) and `runServerWithContext` error paths (startup error, default serveFn, abnormal exit), raising statement coverage from 72.0% to 86.6%.
  - Modified [`README.md`](../README.md):
    - Documented Asynchronous Execution Engine in Key Capabilities (Section 10).
    - Added Asynchronous Job REST API documentation and cURL examples for job submission, status polling, chunked log tailing, cancellation, and queue telemetry.
    - Updated Pure Web Administration Console section to document Tab 9 ("9. Async Jobs & Queue").
    - Added `internal/jobs/` to repository architecture layout tree.
    - Updated Complete REST API Summary table with 6 asynchronous endpoints.
  - Modified [`docs/swagger.yaml`](swagger.yaml), [`docs/swagger.json`](swagger.json), and [`docs/docs.go`](docs.go):
    - Added paths: `/api/v1/jobs`, `/api/v1/jobs/{id}`, `/api/v1/jobs/{id}/logs`, `/api/v1/jobs/{id}/cancel`, and `/api/v1/jobs/queue`.
    - Added definitions: `api.SubmitJobRequest`, `api.SubmitJobResponse`, `api.JobListResponse`, `api.JobLogsResponse`, `api.CancelJobResponse`, `api.QueueStatsResponse`, `jobs.Job`.
  - Modified [`docs/SECURITY_AND_ARCHITECTURE_ANALYSIS.md`](SECURITY_AND_ARCHITECTURE_ANALYSIS.md):
    - Added Section 5 detailing Asynchronous Job Engine & Queue Architecture, process-tree termination, memory limits, RBAC security, Prometheus cardinality bounds, and SHA-256 audit trail integration.
  - Modified [`TEST_READY.md`](../TEST_READY.md):
    - Certified Milestone 5 readiness, corrected Tier 2 test function count, and added per-package statement coverage audit matrix.
  - Modified [`docs/RCA_REGISTER.md`](RCA_REGISTER.md):
    - Added `RCA-042` (Process-Tree Cancellation Latency on Windows Under Multi-Core Test Concurrency).
    - Added `IMP-007` (Unbounded Dynamic Job ID or Action Labels in Prometheus Metrics).
    - Added `IMP-008` (Raw String Interpolation or Unbounded In-Memory Buffering for Live Process Log Streaming).
    - Updated `APP-001` (SQLite and pure-Go in-memory store for `job_history`) and `APP-003` (cryptographic SHA-256 audit verification for job category).
    - Added `IDEA-009` (Job Dependency DAG & Workflow Chaining) and `IDEA-010` (Web Console Live Output Terminal via xterm.js).
  - Modified [`PROJECT.md`](../PROJECT.md):
    - Marked Milestone 5 as `DONE` (100% verification, docs, OpenAPI, registers).
  - Modified [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md):
    - Recorded `ACT-048`.
- **Result**:
  - `go test -v -cover ./...`: 100% pass across all 11 packages (461/461 tests passing, coverage >=80% on all packages).
  - `go test -v ./tests/e2e/...`: 100% pass (88/88 tests passing across all 4 tiers).
  - `go vet ./...`: exit code 0 (zero copylocks, zero formatting warnings).
  - GitHub Issue [#96](https://github.com/jmrenouard/api_executor/issues/96).

### `ACT-047` — 4-Tier End-to-End (E2E) Test Suite Expansion for Asynchronous Action Execution, Job Queue, and Live Logs (Milestone 4)
- **Timestamp (UTC)**: `2026-11-09T10:25:00Z`
- **GitHub Issue**: [#94](https://github.com/jmrenouard/api_executor/issues/94)
- **Branch**: `test/issue-94-4-tier-e2e-async-jobs`
- **Request**:
  - Implement Milestone 4 of the asynchronous action execution architecture for API Executor (`go-admin-tool`), expanding the End-to-End (E2E) opaque-box test suite across all 4 tiers in `tests/e2e/`.
  - Wire `jobs.Engine` into `tests/e2e/setup_test.go` and implement client helpers for `/api/v1/jobs/*`.
  - Add 22 new tests across Tiers 1–4 covering command/plugin submission, status polling, pagination, log chunk tailing, cancellation, RBAC scopes, scoped service accounts, Prometheus metrics, SHA-256 audit chaining, and batch prioritization.
  - Update `TEST_INFRA.md` and `TEST_READY.md`.
  - Mark Milestone 4 DONE in `PROJECT.md`.
- **Changes**:
  - Modified [`tests/e2e/setup_test.go`](../tests/e2e/setup_test.go): wired `JobEngine`, cross-platform test commands, HTTP and polling helpers (`httpSubmitJob`, `httpGetJob`, `httpListJobs`, `httpGetJobLogs`, `httpCancelJob`, `httpGetJobQueue`, `pollJobTerminal`, `pollJobLogsUntilEOF`), and graceful worker pool shutdown.
  - Modified [`tests/e2e/tier1_feature_test.go`](../tests/e2e/tier1_feature_test.go): added 6 Feature 6 tests covering command and plugin submission, status transitions, pagination & status filtering, queue telemetry, and chunked log streaming until EOF.
  - Modified [`tests/e2e/tier2_boundary_test.go`](../tests/e2e/tier2_boundary_test.go): added 9 boundary tests covering missing required fields, invalid job type, plugin job without plugin_id, 404s on non-existent job ID across subroutes, 409 Conflict on cancelling already terminal job, negative pagination sanitization, malformed JSON body, timeout enforcement (`timed_out`), and queue capacity backpressure (HTTP 429 Too Many Requests).
  - Modified [`tests/e2e/tier3_cross_feature_test.go`](../tests/e2e/tier3_cross_feature_test.go): added 5 cross-feature tests covering two-tier RBAC scopes and service account action allowlists, cryptographic SHA-256 audit hash chaining across job lifecycle (`job.enqueued` -> `job.started` -> `job.completed`/`job.cancelled`) and verify endpoint, Prometheus telemetry invariants and dynamic route normalization (`/api/v1/jobs/:id/logs`), high-concurrency 30-goroutine priority heap race, and async job cancellation with immediate subprocess group termination.
  - Modified [`tests/e2e/tier4_real_world_test.go`](../tests/e2e/tier4_real_world_test.go): added 2 production scenarios covering SRE operational batch diagnostic workflow with chunked log streaming & mid-flight cancellation, and enterprise multi-tenant isolation with actor-scoped queries and audit segregation.
  - Modified [`TEST_INFRA.md`](../TEST_INFRA.md): documented Feature 6 test architecture across all four tiers, updated `e2eTestServer` construction, and credentials matrix.
  - Modified [`TEST_READY.md`](../TEST_READY.md): published updated readiness breakdown certifying 88 E2E tests passing (100% pass) and 461 full repository tests.
  - Modified [`PROJECT.md`](../PROJECT.md): marked Milestone 4 as DONE.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded ACT-047.
- **Result**:
  - `go test -v ./tests/e2e/...`: 100% pass (88/88 tests passing, zero failures).
  - `go test -v -cover ./...`: 100% pass (461/461 tests passing across all 11 packages).
  - `go vet ./...`: exit code 0 (zero warnings).
  - GitHub Issue [#94](https://github.com/jmrenouard/api_executor/issues/94).

### `ACT-046` — Web Administration Console Tab 9 Integration and Web Console Test Suite Expansion (Milestone 3)
- **Timestamp (UTC)**: `2026-11-09T09:45:00Z`
- **GitHub Issue**: [#92](https://github.com/jmrenouard/api_executor/issues/92)
- **Branch**: `feat/issue-92-web-console-tab-9-async-jobs`
- **Request**:
  - Implement Milestone 3 of the asynchronous action execution architecture for API Executor (`go-admin-tool`), providing an interactive Web Administration Console interface (Tab 9: "9. Async Jobs & Queue") in `web/static/index.html` and companion test suite in `internal/api/web_console_test.go`.
  - Add Tab 9 navigation button, queue telemetry badges (depth, active workers, total workers, capacity), job submission card (command/plugin, priority, timeout override), execution history table with status filtering and pagination, and live streaming log viewer modal with auto-scroll and cancel button.
  - Implement Alpine.js methods in `adminConsole()`: `fetchQueueTelemetry`, `submitAsyncJob`, `loadJobsHistory`, `cancelJob`, `openLogModal`, `pollJobLogs`, `closeLogModal`, `copyLogOutput`.
  - Expand `internal/api/web_console_test.go` with `TestWebAdministrationConsole_Tab9_JobsQueueStructure` and `TestWebAdministrationConsole_Tab9_FormControlsAndEndpoints`.
- **Changes**:
  - Modified [`web/static/index.html`](../web/static/index.html):
    - Added Tab 9 to `tabs` navigation getter with dynamic queue badge.
    - Added `:data-tab="tab.id"` to navigation tab buttons.
    - Added Tab 9 section `#tab-jobs` with telemetry cards, submission form, history table, and live log modal `#job-log-modal`.
    - Added Alpine.js reactive state properties and methods for jobs API interaction.
  - Modified [`internal/api/web_console_test.go`](../internal/api/web_console_test.go):
    - Added Tab 9 markers to `TestWebAdministrationConsoleServed`.
    - Added `TestWebAdministrationConsole_Tab9_JobsQueueStructure` asserting DOM/Alpine structure.
    - Added `TestWebAdministrationConsole_Tab9_FormControlsAndEndpoints` asserting JS API references and end-to-end HTTP integration.
  - Modified [`PROJECT.md`](../PROJECT.md):
    - Marked Milestone 2 as `DONE` (PR #89, #91; 437 tests pass, Gate 2 PASS).
    - Marked Milestone 3 as `DONE` (PR #93; 439 tests pass, Gate 3 PASS).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-046`.
- **Result**:
  - `go test -v -run TestWebAdministrationConsole ./internal/api/...`: 100% pass (6/6 tests passing).
  - `go test -v -cover ./...`: 100% pass (439 tests passing across all 11 packages, zero regressions).
  - `go vet ./...`: exit code 0 (zero warnings).
  - GitHub Issue [#92](https://github.com/jmrenouard/api_executor/issues/92), Pull Request #93 opened and merged into `main`.

### `ACT-045` — Synchronize Job Status Reads to Eliminate Data Race Under Race Detector (Milestone 2 Iteration 2 Remediation)
- **Timestamp (UTC)**: `2026-11-09T09:05:00Z`
- **GitHub Issue**: [#90](https://github.com/jmrenouard/api_executor/issues/90)
- **Branch**: `fix/issue-90-job-status-data-race`
- **Request**:
  - Remediate Go runtime data race detected under `-race` in `internal/api` between `(*WorkerPool).runJob()` / `(*Job).SetRunning()` (`internal/jobs/job.go:222`) and `(*APIEnv).SubmitJobHandler()` (`internal/api/job_handlers.go:256`).
  - Synchronize status reads across `internal/api/job_handlers.go`:
    1. Replace unsynchronized read `job.Status` with `jobs.StatusQueued` in `SubmitJobResponse` (line 256), guaranteeing deterministic HTTP 202 Accepted response contract with zero lock contention.
    2. Replace direct field read `status = job.Status` with thread-safe getter `status = job.GetStatus()` in `GetJobLogsHandler` (line 479).
    3. Replace direct field read `if job.Status.IsTerminal()` with thread-safe getter `if job.GetStatus().IsTerminal()` in `CancelJobHandler` (line 518).
  - Verify zero data races under Linux race detector (`go test -race ./internal/api/...`) and 100% passing tests under Windows (`go test -v -cover ./...`, `go vet ./...`).
- **Changes**:
  - Modified [`internal/api/job_handlers.go`](../internal/api/job_handlers.go):
    - Replaced `job.Status` with `jobs.StatusQueued` in `SubmitJobResponse` at line 256.
    - Replaced `job.Status` with `job.GetStatus()` in `GetJobLogsHandler` at line 479.
    - Replaced `job.Status.IsTerminal()` with `job.GetStatus().IsTerminal()` in `CancelJobHandler` at line 518.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-045`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-041`.
- **Result**:
  - `go test -race` under WSL Ubuntu 24.04: 100% pass across all 17 job handler tests, challenger stress tests, and adversarial state-machine tests with 0 data races.
  - `internal/jobs` package under WSL `-race`: 100% pass (33/33 tests).
  - `go vet ./...` (Windows): exit code 0 (zero copylocks warnings).
  - `go test -v -cover ./...` (Windows): 100% pass (432/432 tests passing across all 11 packages).
  - GitHub Issue [#90](https://github.com/jmrenouard/api_executor/issues/90), PR opened and merged into `main`.

### `ACT-044` — Async Job REST API Endpoints, RBAC Scopes, Prometheus Metrics, and Audit Integration (Milestone 2)
- **Timestamp (UTC)**: `2026-11-09T08:50:00Z`
- **GitHub Issue**: [#88](https://github.com/jmrenouard/api_executor/issues/88)
- **Branch**: `feat/issue-88-async-job-rest-api-rbac-and-metrics`
- **Request**:
  - Implement Milestone 2 of the asynchronous action execution architecture for API Executor (`go-admin-tool`), exposing REST API endpoints for job submission, query, log streaming, cancellation, and queue telemetry with RBAC authorization, Prometheus metrics, and SHA-256 audit logging.
  - Decouple telemetry reporting via `jobs.MetricsReporter` interface in `internal/jobs/engine.go` to prevent cyclic package imports between `jobs` and `api`.
  - Add RBAC scopes `jobs:submit`, `jobs:read`, `jobs:cancel` to `internal/auth/manager.go`, granting Operator all 3, Viewer `jobs:read`, and Service `jobs:submit` and `jobs:read`.
  - Add `JobEngine *jobs.Engine` field to `api.APIEnv` and assign permissions to anonymous fallback principal when `RequireAuth == false`.
  - Create `internal/api/job_metrics.go` defining Prometheus gauges (`job_queue_depth`, `job_workers_active`, `job_workers_total`), counters (`job_executions_total` with `status`, `action`), and histogram (`job_execution_duration_seconds` with `action`), implementing `jobs.MetricsReporter`.
  - Create `internal/api/job_handlers.go` implementing DTOs and 6 endpoints:
    - `POST /api/v1/jobs` (202 Accepted, Location header, two-tier RBAC validating `jobs:submit` and command/plugin execution scope).
    - `GET /api/v1/jobs` (status/type/action/actor_id filters, limit, offset, pagination).
    - `GET /api/v1/jobs/{id}` (job details, 200 or 404).
    - `GET /api/v1/jobs/{id}/logs?offset=...` (chunked live log stream, next_offset, truncated, eof).
    - `POST /api/v1/jobs/{id}/cancel` (cancellation, 200 or 409 Conflict if terminal).
    - `GET /api/v1/jobs/queue` (queue stats telemetry).
  - Update `internal/api/router.go`: register `/api/v1/jobs` and `/api/v1/jobs/queue` in `knownStaticPaths`, update `normalizeMetricPath` to normalize dynamic job paths to `/api/v1/jobs`, `/api/v1/jobs/queue`, `/api/v1/jobs/:id`, `/api/v1/jobs/:id/logs`, `/api/v1/jobs/:id/cancel` preventing Prometheus cardinality explosion, and mount routes on mux.
  - Wire production runtime in `cmd/server/main.go`: initialize `JobStore`, construct job executor bridging `core.ExecuteCommandWithContext` and `plugins.Registry.Execute`, instantiate and start `jobs.Engine`, inject `api.NewJobMetricsReporter()`, wire `apiEnv.JobEngine`, and register graceful shutdown in `cleanup()`.
  - Write comprehensive unit tests in `internal/api/job_handlers_test.go` and `internal/api/router_test.go`.
- **Changes**:
  - Modified [`internal/jobs/engine.go`](../internal/jobs/engine.go):
    - Added `MetricsReporter` interface and `SetMetricsReporter`/`GetMetricsReporter`.
    - Wired reporter hooks into `Enqueue`, `CancelJob`, and `handleJobExecution`.
  - Modified [`internal/auth/manager.go`](../internal/auth/manager.go):
    - Defined scope constants `ScopeJobsSubmit = "jobs:submit"`, `ScopeJobsRead = "jobs:read"`, `ScopeJobsCancel = "jobs:cancel"`.
    - Updated `defaultScopesForRole` to grant appropriate scopes to `operator`, `viewer`, and `service` roles.
  - Modified [`internal/api/handlers.go`](../internal/api/handlers.go):
    - Added `JobEngine *jobs.Engine` field to `APIEnv`.
  - Modified [`internal/api/auth_handlers.go`](../internal/api/auth_handlers.go):
    - Added `jobs:submit`, `jobs:read`, `jobs:cancel` to anonymous principal scopes when `RequireAuth == false`.
  - Created [`internal/api/job_metrics.go`](../internal/api/job_metrics.go):
    - Implemented Prometheus metrics and `jobs.MetricsReporter` integration.
  - Created [`internal/api/job_handlers.go`](../internal/api/job_handlers.go):
    - Implemented DTOs, RBAC checks, audit rejection logging, and handlers for all 6 endpoints.
  - Modified [`internal/api/router.go`](../internal/api/router.go):
    - Added static routes and normalized dynamic job paths in `normalizeMetricPath`. Mounted handlers.
  - Modified [`cmd/server/main.go`](../cmd/server/main.go):
    - Bootstrapped `jobs.Engine` with database store, executor, metrics reporter, and graceful shutdown.
  - Created [`internal/api/job_handlers_test.go`](../internal/api/job_handlers_test.go):
    - 18 comprehensive tests covering all endpoints, 400, 401, 403, 404, 409, 429, log chunking, metrics, and audit integration.
  - Modified [`internal/api/router_test.go`](../internal/api/router_test.go):
    - Added table test cases for job route normalization and verified Prometheus metric path isolation.
  - Modified [`internal/jobs/m1_stress_challenge_test.go`](../internal/jobs/m1_stress_challenge_test.go):
    - Applied 800ms Windows cancellation latency threshold under full multi-core suite load.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-044`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-040`, `APP-010`, and `IDEA-008`.
- **Result**:
  - `go vet ./...` exits with code 0 (zero copylocks warnings, clean static analysis).
  - `go test -v -cover ./...` passes 100% (420/420 tests passing across all 11 packages).
  - Statement coverage: `internal/api` at 84.1%, `internal/jobs` at 85.5% (both exceeding 80% requirement).
  - GitHub Issue [#88](https://github.com/jmrenouard/api_executor/issues/88), PR pending.

### `ACT-043` — Resolve Copylocks Violations, Log Buffer Memory Leak, and pruneTicker Data Race (Milestone 1 Iteration 2 Remediation)
- **Timestamp (UTC)**: `2026-11-09T08:40:00Z`
- **GitHub Issue**: [#86](https://github.com/jmrenouard/api_executor/issues/86)
- **Branch**: `fix/issue-86-copylocks-and-engine-concurrency`
- **Request**:
  - Remediate 3 blocking defects identified during Milestone 1 Gate 1 review:
    1. 9 copylocks violations (`go vet ./...`): `Snapshot()` copied `sync.RWMutex`, `MemoryJobStore.jobs` was `map[string]Job` copying locks on map lookup/assignment, test assertions passed lock-bearing struct to `t.Errorf` or `&snap`.
    2. `Engine.logBuffers` unbounded memory leak: `Enqueue` did not evict allocated `JobLogBuffer` on store or queue error; `pruneLoop` never evicted terminal job log buffers.
    3. `Engine.pruneLoop` data race on `pruneTicker` and SIGSEGV panic during `Shutdown`, unsynchronized `job.ResultData` write, and duplicate worker state transitions.
- **Changes**:
  - Modified [`internal/jobs/job.go`](../internal/jobs/job.go):
    - Changed `Snapshot()` to return `*Job` constructed via struct literal without copying `mu sync.RWMutex`.
    - Added thread-safe accessors `SetResultData(res any)` and `GetResultData() any` protected by `j.mu.Lock()` / `j.mu.RLock()`.
  - Modified [`internal/jobs/store.go`](../internal/jobs/store.go):
    - Changed `MemoryJobStore.jobs` from `map[string]Job` to `map[string]*Job`.
    - Updated `GetJob` and `ListJobs` to return cloned `*Job` snapshots, preserving caller immutability without lock copies.
  - Modified [`internal/jobs/engine.go`](../internal/jobs/engine.go):
    - Added `pruneWg sync.WaitGroup` to `Engine` struct.
    - Updated `Start()` to pass local `ticker *time.Ticker` to `pruneLoop(ticker *time.Ticker)` stack and increment `e.pruneWg.Add(1)`.
    - Added `PruneLogBuffers()` public method and `pruneLogBuffers()` private eviction helper to evict terminal buffers older than `MaxJobAge` or pruned from store.
    - Added buffer cleanup (`delete(e.logBuffers, jobID)` and `job.SetLogBuffer(nil)`) upon `e.store.SaveJob` or `e.queue.Enqueue` error in `Enqueue`.
    - Updated `Shutdown` to reset `e.logBuffers = make(map[string]*JobLogBuffer)` and await `e.pruneWg.Wait()` with `ctx.Done()` timeout.
    - Replaced unsynchronized write `job.ResultData = res` with `job.SetResultData(res)` in `handleJobExecution`.
  - Modified [`internal/jobs/worker.go`](../internal/jobs/worker.go):
    - Guarded both failure transitions and panic recovery with `if !job.GetStatus().IsTerminal()`.
    - Replaced direct `job.ResultData` read with `job.GetResultData()`.
  - Modified [`internal/jobs/jobs_test.go`](../internal/jobs/jobs_test.go):
    - Fixed lock copying in `t.Errorf` formatting.
    - Added `TestEngineLogBufferEvictionOnEnqueueFailure` and `TestEngineLogBufferPruning`.
  - Modified [`internal/jobs/m1_stress_challenge_test.go`](../internal/jobs/m1_stress_challenge_test.go):
    - Fixed `store.SaveJob(&snap)` call to `store.SaveJob(snap)` since `Snapshot()` returns `*Job`.
    - Tightened polling sleep to 10ms and adjusted cancellation latency threshold to 800ms for Windows parallel test runs.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-043`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-038` and `RCA-039`.
- **Result**:
  - `go vet ./...` exits with code 0 (zero copylocks warnings across entire repository).
  - `go test -cover ./...` passes 100% (384/384 tests passing across all 11 packages).
  - `go test -v -race ./internal/jobs/...` (WSL) passes 100% (40/40 tests) with 0 data races.
  - Statement coverage for `internal/jobs`: 86.2%.
  - GitHub Issue [#86](https://github.com/jmrenouard/api_executor/issues/86), PR pending.

### `ACT-042` — Implement Core Asynchronous Job Engine and Queue Worker Pool (Milestone 1)
- **Timestamp (UTC)**: `2026-11-09T08:10:00Z`
- **GitHub Issue**: [#84](https://github.com/jmrenouard/api_executor/issues/84)
- **Branch**: `feat/issue-84-async-job-engine-and-worker-pool`
- **Request**:
  - Implement Milestone 1 of the asynchronous action execution architecture for API Executor (`go-admin-tool`), decoupling long-running operations from synchronous HTTP threads.
  - Enhance `internal/core/executor.go` with `ExecuteCommandWithContext` to propagate cancellation contexts, timeout deadlines, and an optional real-time streaming `io.Writer`, with process tree termination and `WaitDelay = 200ms` on Windows and Unix, while preserving backward compatibility for `ExecuteCommandWithTimeout`.
  - Augment `internal/database/db.go` `Init()` to automatically create `job_history` table and composite indexes on `status`, `action`, `actor_id`, and `created_at DESC`.
  - Create `internal/jobs/job.go`: domain models (`Job`, `JobStatus`, `Priority`, `JobRequest`, `JobFilter`) with thread-safe `sync.RWMutex`, `Snapshot()`, and custom `MarshalJSON()`.
  - Create `internal/jobs/buffer.go`: concurrency-safe bounded `JobLogBuffer` (2 MiB limit) supporting simultaneous subprocess stdout/stderr writes, non-blocking overflow draining, chunked reads (`ReadChunk(offset)`), and EOF notification.
  - Create `internal/jobs/queue.go`: thread-safe priority queue backed by `container/heap` with priority tiers (`High`, `Normal`, `Low`), FIFO tie-breaking (`CreatedAt` and sequence counter), $O(\log N)$ queue-time cancellation (`Remove(jobID)`), and backpressure capacity (`ErrQueueFull`).
  - Create `internal/jobs/worker.go`: bounded `WorkerPool` with configurable goroutine workers, active job context cancellation, timeout enforcement, panic recovery, and graceful queue draining (`Shutdown(ctx)`).
  - Create `internal/jobs/store.go`: `JobStore` interface with `SQLiteJobStore` (upsert queries, indexed filtering, pagination, retention pruning) and thread-safe deep-cloning `MemoryJobStore` fallback for `CGO_ENABLED=0` pure-Go execution.
  - Create `internal/jobs/engine.go`: central `Engine` facade coordinating queue, workers, store, log buffers, and SHA-256 hash-chained audit trail (`Category: "job"`).
  - Add comprehensive unit tests in `internal/jobs/*_test.go` and verify 100% pass across all packages with $\ge 80\%$ statement coverage.
- **Changes**:
  - Modified [`internal/core/executor.go`](../internal/core/executor.go):
    - Added `ErrCommandCancelled` and `IsCommandCancelled` helpers.
    - Updated `IsCommandFailure` to classify cancelled commands as failures.
    - Added `ExecuteCommandWithContext(ctx, cmdDef, timeout, liveWriter)` using `io.MultiWriter`, `configureCommandProcessGroup`, and `cmd.WaitDelay = 200ms`.
    - Refactored `ExecuteCommand` and `ExecuteCommandWithTimeout` to delegate to `ExecuteCommandWithContext`.
  - Modified [`internal/core/executor_test.go`](../internal/core/executor_test.go):
    - Added tests for `ExecuteCommandWithContext` (success, live stream writing, context cancellation) and `IsCommandCancelled`.
  - Modified [`internal/database/db.go`](../internal/database/db.go):
    - Added `job_history` table creation and indexes (`idx_job_history_status`, `idx_job_history_action`, `idx_job_history_actor_id`, `idx_job_history_created_at`) to `Init()`.
  - Modified [`internal/database/db_test.go`](../internal/database/db_test.go):
    - Added `TestDBInit_JobHistory` asserting `job_history` table creation upon initialization.
  - Created [`internal/jobs/job.go`](../internal/jobs/job.go):
    - Domain models (`Job`, `JobStatus`, `Priority`, `JobRequest`, `JobFilter`).
    - Thread-safe mutation and access methods (`Snapshot`, `MarshalJSON`, `SetRunning`, `SetCompleted`, `SetFailed`, `SetTimedOut`, `Cancel`, `SetCancelledFinal`).
  - Created [`internal/jobs/buffer.go`](../internal/jobs/buffer.go):
    - `JobLogBuffer` bounded to 2 MiB (`DefaultMaxLogBytes`), non-blocking overflow draining, chunked reads, EOF notification.
  - Created [`internal/jobs/queue.go`](../internal/jobs/queue.go):
    - Heap-backed priority queue with `High`, `Normal`, `Low` tiers, monotonic sequence tie-breaking, and backpressure.
  - Created [`internal/jobs/worker.go`](../internal/jobs/worker.go):
    - Bounded worker pool with active context cancellation, timeout enforcement, panic recovery, and clean draining.
  - Created [`internal/jobs/store.go`](../internal/jobs/store.go):
    - `JobStore` interface, `MemoryJobStore` (pure-Go thread-safe in-memory fallback), and `SQLiteJobStore` (persistent table with upserts and pruning).
  - Created [`internal/jobs/engine.go`](../internal/jobs/engine.go):
    - Central `Engine` facade providing `Enqueue`, `GetJob`, `ListJobs`, `GetJobLogs`, `CancelJob`, `QueueStats`, `Shutdown`, and cryptographic audit trail logging.
  - Created [`internal/jobs/jobs_test.go`](../internal/jobs/jobs_test.go) and [`internal/jobs/store_test.go`](../internal/jobs/store_test.go):
    - 21 unit tests covering all components, queue priorities, tie-breaking, worker execution, cancellation, timeouts, panic recovery, buffer truncation, chunked reads, memory/SQLite stores, pruning, and SHA-256 audit chaining.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-042`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): documented `APP-009` and `IDEA-007`.
- **Result**:
  - Full project test suite: 100% pass rate (`365 passed in 11 packages`, 0 failures).
  - `internal/jobs` package statement coverage: 84.2%.

### `ACT-041` — Publish Release v2.0.0 and Technical Deep-Dive Articles on jmrenouard.fr
- **Timestamp (UTC)**: `2026-11-08T23:05:00Z`
- **GitHub Issue**: Release Publication (`v2.0.0`)
- **Branch**: `main` (Tag `v2.0.0`)
- **Request**:
  - Author and publish official release notes in `docs/release_notes_v2.0.0.md` detailing the v2.0.0 release of API Executor (`go-admin-tool`), consolidating zero-trust execution, 305+ plugins across 10 domains, and the four major performance optimizations (PRs #77, #79, #81, #83).
  - Draft and publish two comprehensive technical deep-dive articles (English and French) for jmrenouard.fr in `docs/articles/` with valid YAML frontmatter, covering the shift to agentic MCP workloads, architectural challenges, the four performance optimizations with code references, and production verification metrics.
  - Cut annotated git tag `v2.0.0` and publish official semantic release on GitHub using `gh release create`.
  - Verify that the full project test suite executes and passes 100% across all 10 packages with $\ge 80\%$ statement coverage.
- **Changes**:
  - Created [`docs/release_notes_v2.0.0.md`](release_notes_v2.0.0.md):
    - Detailed platform capabilities, Model Context Protocol (MCP) server implementation, 305+ plugins, cryptographic SHA-256 tamper-evident audit trail, and test verification summary.
    - Documented all 4 performance optimizations: O(1) auth hash indexing (PR #77), regex precompilation & sorted catalog cache (PR #79), bounded subprocess output buffer (PR #81), and persistent file handles / lock decoupling / direct db.Exec (PR #83).
  - Added [`docs/articles/2026-11-08-optimizing-api-executor-for-scale-and-mcp-workloads.en.md`](articles/2026-11-08-optimizing-api-executor-for-scale-and-mcp-workloads.en.md) (626 lines) with English YAML frontmatter and technical architecture breakdown.
  - Added [`docs/articles/2026-11-08-optimisation-api-executor-haute-performance-mcp.fr.md`](articles/2026-11-08-optimisation-api-executor-haute-performance-mcp.fr.md) (625 lines) with French YAML frontmatter and matching technical depth.
  - Tagged `v2.0.0` with annotated release message and published GitHub release via `gh release create`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-041`.
- **Result**:
  - Full project test suite: 100% pass rate (`339 passed in 10 packages`), coverage $\ge 80\%$ across all packages.
  - Annotated git tag: `v2.0.0` created and pushed to origin.
  - GitHub Release: `v2.0.0` published successfully and verified via `gh release view v2.0.0`.

### `ACT-040` — Persist Append File Handles in Audit & MCP, Decouple I/O from Memory Locks, and Use Direct `db.Exec`
- **Timestamp (UTC)**: `2026-11-08T22:15:00Z`
- **GitHub Issue**: [#82](https://github.com/jmrenouard/api_executor/issues/82)
- **Branch**: `perf/issue-82-persistent-io-handles-and-exec`
- **Request**:
  - Persist open append file handles (`*os.File`) in `AuditLogger` (`internal/audit/audit.go`) and `mcp.Server` (`internal/mcp/server.go`) with clean `Close() error` and `HasOpenFile()` / `HasOpenTraceFile()` lifecycle methods invoked during server shutdown (`cmd/server/main.go`).
  - Decouple JSONL file, SQLite, and structured-logger I/O from the in-memory slice lock (`al.mu`) in `AuditLogger.Record` so concurrent readers (`Query`, `VerifyChain`, `Count`) are not blocked by disk or SQLite writes.
  - Replace `db.Prepare` + `defer stmt.Close()` in `DB.RecordAction` (`internal/database/db.go`) with direct `db.Exec`.
- **Changes**:
  - Updated [`internal/audit/audit.go`](../internal/audit/audit.go):
    - Added `fileMu sync.Mutex` and `file *os.File` to `AuditLogger`, opened once in `NewAuditLogger` when `cfg.FilePath != ""`, and exposed `Close() error` and `HasOpenFile() bool`.
    - Released `al.mu.Unlock()` immediately after appending to `al.events` in `Record` so JSONL file writes (`al.fileMu`), SQLite inserts (`al.db.Exec`), and structured logging execute outside the in-memory ring-buffer lock.
  - Updated [`internal/mcp/server.go`](../internal/mcp/server.go):
    - Added `fileMu sync.Mutex` and `traceFile *os.File` to `Server`, opened once in `NewServer` when `cfg.TraceFilePath != ""`, and exposed `Close() error` and `HasOpenTraceFile() bool`.
    - Updated `recordTrace` to write JSONL traces to the persistent `s.traceFile` under `s.fileMu`.
  - Updated [`internal/database/db.go`](../internal/database/db.go):
    - Replaced per-call `db.Prepare` + `defer stmt.Close()` in `RecordAction` with direct `db.Exec`.
  - Updated [`cmd/server/main.go`](../cmd/server/main.go):
    - Wired `mcpServer.Close()` and `auditLogger.Close()` into `cleanup` during server shutdown.
  - Updated [`internal/audit/audit_test.go`](../internal/audit/audit_test.go) and [`internal/mcp/server_test.go`](../internal/mcp/server_test.go):
    - Verified `HasOpenFile()`, `HasOpenTraceFile()`, and `Close()` lifecycle.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-040`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-037`.
- **Result**:
  - Package test suites: 100% pass rate (`23 passed in 4 packages` across `internal/audit`, `internal/mcp`, `internal/database`, `cmd/server`).
  - Full project test suite: 100% pass rate (`339 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #82.

### `ACT-039` — Bound Subprocess Output Capture with `MaxCommandOutputBytes` to Prevent Memory Exhaustion
- **Timestamp (UTC)**: `2026-11-08T22:10:00Z`
- **GitHub Issue**: [#80](https://github.com/jmrenouard/api_executor/issues/80)
- **Branch**: `perf/issue-80-bounded-command-output`
- **Request**:
  - In `internal/core/executor.go`, `ExecuteCommandWithTimeout` previously used `cmd.CombinedOutput()`, which buffered the entire subprocess stdout and stderr into an unbounded `bytes.Buffer` before returning, risking heap exhaustion if a subprocess produced hundreds of megabytes of output before its timeout expired.
  - Bound combined subprocess output capture to `MaxCommandOutputBytes` (1 MiB) using a `limitedOutputBuffer` writer that discards excess bytes beyond the ceiling while allowing the subprocess to drain cleanly and appending a deterministic truncation notice (`\n...[output truncated at 1048576 bytes]`).
  - Add unit verification in `internal/core/executor_test.go` (`TestLimitedOutputBufferAndMaxCommandOutputBytes`).
- **Changes**:
  - Updated [`internal/core/executor.go`](../internal/core/executor.go):
    - Defined `MaxCommandOutputBytes = 1 << 20` (1 MiB) and `outputTruncationSuffix`.
    - Implemented `limitedOutputBuffer` (`newLimitedOutputBuffer`, `Write`, `Truncated`, `String`) and wired `cmd.Stdout = outBuf` and `cmd.Stderr = outBuf` with `cmd.Run()` inside `ExecuteCommandWithTimeout`.
  - Updated [`internal/core/executor_test.go`](../internal/core/executor_test.go):
    - Added `TestLimitedOutputBufferAndMaxCommandOutputBytes` verifying exact boundary retention, truncation notice formatting, and normal execution under the limit.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-039`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-036`.
- **Result**:
  - Package test suite: 100% pass rate (`40 passed in internal/core`).
  - Full project test suite: 100% pass rate (`339 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #80.

### `ACT-038` — Pre-compile Parameter Regexes, Cache Sorted Plugin Catalog, and Reject Composite Parameter Types
- **Timestamp (UTC)**: `2026-11-08T22:03:00Z`
- **GitHub Issue**: [#78](https://github.com/jmrenouard/api_executor/issues/78)
- **Branch**: `perf/issue-78-plugins-regex-and-catalog-cache`
- **Request**:
  - Pre-compile parameter validation regular expressions inside `NewDeclarativePlugin` (`internal/plugins/declarative.go`) so `DeclarativePlugin.Execute` evaluates pre-compiled `*regexp.Regexp` instances in `O(1)` without runtime `regexp.Compile` overhead.
  - Reject non-scalar composite parameter types (slices, maps, structs) in `DeclarativePlugin.Execute` before string conversion, and fix the unescaped hyphen in `plugins/containerops/docker-container-stats.yaml` (`^[a-zA-Z0-9. _\t{}-]+$`).
  - Cache the sorted `[]PluginInfo` catalog snapshot in `Registry` (`internal/plugins/plugin.go`) and invalidate on `Register`, `RegisterOrReplace`, and `Unregister` to eliminate repeated `O(N log N)` sorting across 305 plugins on every catalog query.
  - Add unit verification in `internal/plugins/plugins_test.go` (`TestDeclarativePlugin_PrecompiledRegexAndRegistryCatalogCache`).
- **Changes**:
  - Updated [`internal/plugins/declarative.go`](../internal/plugins/declarative.go):
    - Added `compiledRegex map[string]*regexp.Regexp` to `DeclarativePlugin`, populated during `NewDeclarativePlugin`, and exposed `PrecompiledRegexCount()`.
    - Added composite `reflect.Kind` check in `DeclarativePlugin.Execute` rejecting slices, maps, structs, arrays, functions, channels, and pointers prior to regex validation.
    - Used pre-compiled regex instances during parameter validation in `DeclarativePlugin.Execute`.
  - Updated [`plugins/containerops/docker-container-stats.yaml`](../plugins/containerops/docker-container-stats.yaml):
    - Moved literal hyphen to the end of the character class (`^[a-zA-Z0-9. _\t{}-]+$`) to prevent an unintended ASCII range (`\t` to `{`).
  - Updated [`internal/plugins/plugin.go`](../internal/plugins/plugin.go):
    - Added `sortedCache []PluginInfo` and `cacheValid bool` to `Registry`, implemented `getSortedCatalog()` and `CatalogCachePopulated()`, and invalidated the cache on `Register`, `RegisterOrReplace`, and `Unregister`.
  - Updated [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go):
    - Added `TestDeclarativePlugin_PrecompiledRegexAndRegistryCatalogCache` asserting pre-compiled regex count and catalog cache population/invalidation.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-038`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-035`.
- **Result**:
  - Package test suite: 100% pass rate (`72 passed in internal/plugins`).
  - Full project test suite: 100% pass rate (`338 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #78.

### `ACT-037` — Optimize Credential Authentication with O(1) Hash Indexing
- **Timestamp (UTC)**: `2026-11-08T21:57:00Z`
- **GitHub Issue**: [#76](https://github.com/jmrenouard/api_executor/issues/76)
- **Branch**: `perf/issue-76-auth-o1-hash-indexing`
- **Request**:
  - In `internal/auth/manager.go`, `Manager.AuthenticateCredential` previously performed an `O(N)` linear scan over all stored Personal Access Tokens (`m.tokens`) and Service Accounts (`m.serviceAccounts`) on every authenticated HTTP request.
  - Introduce `O(1)` secondary hash lookup indices (`tokenByHash` and `serviceAccountByHash`) synchronized across token creation, revocation, user deletion, service account creation/rotation/deletion, and file persistence reload.
  - Add unit verification in `internal/auth/manager_test.go` (`TestAuthenticateCredential_O1HashIndexAndLifecycle`).
- **Changes**:
  - Updated [`internal/auth/manager.go`](../internal/auth/manager.go):
    - Added `tokenByHash` (`TokenHash -> token.ID`) and `serviceAccountByHash` (`KeyHash -> sa.ID`) lookup maps to `Manager`.
    - Implemented `rebuildHashIndicesLocked()`, `TokenIndexSize()`, and `ServiceAccountIndexSize()`.
    - Synchronized hash index entries across `NewManager`, `loadFromFile`, `DeleteUser`, `CreateToken`, `RevokeToken`, `CreateServiceAccount`, `RotateServiceAccountKey`, and `DeleteServiceAccount`.
    - Updated `AuthenticateCredential` to resolve credentials in `O(1)` via hash index lookup while preserving `constantTimeEqualsHex` comparison, revocation, expiration, and active-user checks.
  - Updated [`internal/auth/manager_test.go`](../internal/auth/manager_test.go):
    - Added `TestAuthenticateCredential_O1HashIndexAndLifecycle` verifying `O(1)` index consistency across 100 PATs and 100 service accounts, key rotation index updates, revocation/deletion cleanup, and persistence reload.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-037`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-034`.
- **Result**:
  - Package test suite: 100% pass rate (`5 passed in internal/auth`).
  - Full project test suite: 100% pass rate (`337 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #76.

### `ACT-036` — Optimize E2E Test Setup Directory Parsing and Deduplicate Workflow Governance Rules
- **Timestamp (UTC)**: `2026-11-02T03:30:00Z`
- **GitHub Issue**: [#72](https://github.com/jmrenouard/api_executor/issues/72)
- **Branch**: `refactor/issue-72-optimize-e2e-setup-and-deduplicate-rules`
- **Request**:
  - In `tests/e2e/setup_test.go` (`setupE2ETestServer`), plugin discovery previously iterated all files in `plugins/` via `filepath.WalkDir` and called `pluginReg.LoadDeclarativeDirectory(filepath.Dir(path))` on every matching `.yaml`, `.yml`, or `.json` file. Because directories contain dozens of manifest files, this resulted in O(N^2) redundant parses (~7,800 repeated file reads), slowing down test setup.
  - Optimize `setupE2ETestServer` by tracking visited directories in a `visitedDirs := make(map[string]bool)` lookup so `pluginReg.LoadDeclarativeDirectory(dir)` is called at most once per unique directory.
  - In `.agents/rules/`, multiple redundant workflow rule files (`git-workflow.md`, `github-workflow.md`, `atomic-workflow.md`) overlapped in scope. Consolidate and deduplicate them: keep `atomic-workflow.md` as the single canonical source of truth for the atomic GitHub workflow (incorporating the 8-step lifecycle: Issue -> Branch -> TDD -> Registers -> Commit -> PR -> Merge -> Close with Comment) and remove redundant duplicate files (`git-workflow.md`, `github-workflow.md`).
  - Ensure all governance rules and documentation remain 100% in English.
  - Add non-regression unit tests in `tests/e2e/setup_test.go` (`TestE2ESetup_PluginDirectorySinglePassLoading`) and in `docs/branding_test.go` (`TestAgentRulesConsolidationAndDeduplication`) verifying directory loading and rule deduplication.
- **Changes**:
  - Updated [`tests/e2e/setup_test.go`](../tests/e2e/setup_test.go):
    - Added `visitedDirs := make(map[string]bool)` caching visited manifest directories during `filepath.WalkDir`, ensuring single-pass `LoadDeclarativeDirectory` execution per folder.
    - Added `TestE2ESetup_PluginDirectorySinglePassLoading` verifying that `e2eTestServer` initializes with 300+ plugins across 10 operational domains and serves valid catalog responses via REST.
  - Updated [`.agents/rules/atomic-workflow.md`](../.agents/rules/atomic-workflow.md):
    - Consolidated canonical 8-step atomic GitHub lifecycle into `atomic-workflow.md` with explicit instructions for issues, branches, TDD, registers, commits, PRs, merges, and issue comments.
  - Removed `.agents/rules/git-workflow.md` and `.agents/rules/github-workflow.md` (redundant duplicates of `atomic-workflow.md`).
  - Updated [`docs/branding_test.go`](../docs/branding_test.go):
    - Added `TestAgentRulesConsolidationAndDeduplication` asserting that `.agents/rules/` contains only `atomic-workflow.md`, `english-only.md`, and `project-governance.md`, and that `atomic-workflow.md` contains all required atomic lifecycle markers.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-036`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-033`.
- **Result**:
  - Package test suites: 100% pass rate (`3 passed in docs`, `66 passed in tests/e2e`).
  - Full project test suite: 100% pass rate (`336 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #72.

### `ACT-035` — Add Web Admin Console Error Boundaries, Coordinate Refreshes with Promise.allSettled, and Fix Auth Header in cURL Snippet
- **Timestamp (UTC)**: `2026-11-02T03:10:00Z`
- **GitHub Issue**: [#70](https://github.com/jmrenouard/api_executor/issues/70)
- **Branch**: `fix/issue-70-web-console-resilience`
- **Request**:
  - Suppress setting `statusBanner` in `loadPrincipal()` on fresh or unauthenticated page loads (`!this.authToken`) to prevent displaying a spurious red error banner upon receiving 401 from `/api/v1/auth/me`.
  - Fix `curlSnippet()` in `web/static/index.html` to generate `-H "Authorization: Bearer ${this.authToken || 'gat_pat_<your_token>'}"` instead of deprecated `X-API-Token`, consistent with `headers()`.
  - Wrap unhandled `fetch()` calls in defensive `try...catch` blocks across all Alpine.js action methods (`activatePresets`, `loginUser`, `createUser`, `deleteUser`, `createPAT`, `revokeToken`, `createServiceAccount`, `rotateServiceAccount`, `deleteServiceAccount`, `registerDeclarativePlugin`, `loadDBTables`, `runDBQuery`, `sendRawMCP`, `renewTLSCertificate`).
  - Coordinate `refreshAll()` with `Promise.allSettled()` to prevent uncoordinated async banner overwrites and uncaught Promise rejections.
  - Add non-regression unit tests in `internal/api/web_console_test.go` asserting these resilience guarantees.
- **Changes**:
  - Updated [`web/static/index.html`](../web/static/index.html):
    - Added `if (this.authToken)` guard in `loadPrincipal()` to suppress error banner when unauthenticated.
    - Updated `curlSnippet()` to format `-H "Authorization: Bearer ..."` instead of `-H "X-API-Token: ..."`.
    - Wrapped all asynchronous fetch actions in defensive `try...catch` blocks with explicit user feedback banners.
    - Updated `refreshAll()` to use `await Promise.allSettled([...])` and made calling methods await completion.
  - Updated [`internal/api/web_console_test.go`](../internal/api/web_console_test.go):
    - Added `TestWebAdministrationConsole_ResilienceGuarantees` asserting Authorization Bearer snippet, banner suppression guard, Promise.allSettled coordination, and defensive try-catch error boundary markers.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-035`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-032`.
- **Result**:
  - Package test suite: 100% pass rate (`130 passed in internal/api`).
  - Full project test suite: 100% pass rate (`334 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #70.

### `ACT-034` — Add Root .dockerignore, Install curl in RedHat Test Container, and Optimize Docker Layer Caching
- **Timestamp (UTC)**: `2026-11-02T02:45:00Z`
- **GitHub Issue**: [#68](https://github.com/jmrenouard/api_executor/issues/68)
- **Branch**: `fix/issue-68-dockerignore-and-redhat-healthcheck`
- **Request**:
  - Create root `.dockerignore` excluding `.git/`, `.worktrees/`, `.agents/`, `*.log`, `*.db`, `*.sqlite*`, `bin/`, `tmp/`, `.vscode/`, `.idea/` to prevent transferring repository metadata, local databases, and temporary build files into Docker build contexts.
  - Update `docker/Dockerfile.redhat` to install `ca-certificates` and `curl-minimal` via `dnf install -y --nodocs` so the healthcheck in `docker-compose.os-test.yml` (`test: ["CMD", "curl", "-k", "-f", "https://localhost:8080/api/v1/commands"]`) succeeds.
  - Optimize root `Dockerfile` and OS test Dockerfiles builder layer caching by placing `RUN go mod download` immediately after `COPY go.mod go.sum ./` before copying the rest of the source code.
  - Add unit verification in `docs/branding_test.go` asserting `.dockerignore` patterns, `Dockerfile` caching structure, and RedHat healthcheck dependencies.
- **Changes**:
  - Created [`.dockerignore`](../.dockerignore):
    - Configured exclusions for `.git`, `.gitignore`, `.worktrees`, `.agents`, `bin/`, `tmp/`, `*.exe`, `*.test`, `*.out`, `*.db`, `*.sqlite*`, `*.log`, `.vscode/`, `.idea/`, `*.swp`, `*.swo`, `coverage.txt`, `coverage.html`, `profile.out`.
  - Updated [`docker/Dockerfile.redhat`](../docker/Dockerfile.redhat):
    - Added `RUN go mod download` in builder stage.
    - Added `ca-certificates` and `curl-minimal` to `dnf install -y --nodocs` in UBI9 runtime image.
  - Updated [`docker/Dockerfile.ubuntu`](../docker/Dockerfile.ubuntu):
    - Added `RUN go mod download` in builder stage for consistent layer caching.
  - Updated [`Dockerfile`](../Dockerfile):
    - Placed `RUN go mod download` and `RUN go install github.com/swaggo/swag/cmd/swag@latest` before `COPY . .` to maximize layer cache hits when source code changes.
  - Updated [`docs/branding_test.go`](../docs/branding_test.go):
    - Added `TestDockerHygieneAndIgnoreRules` asserting root `.dockerignore` rules, root `Dockerfile` caching order, and `docker/Dockerfile.redhat` curl installation.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-034`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-031`.
- **Result**:
  - Package test suite: 100% pass rate (`2 passed in docs`).
  - Full project test suite: 100% pass rate (`333 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #68.

### `ACT-033` — Harden Cryptographic HMAC Verification, Path Traversal Bounds, and MCP Admin Authorization
- **Timestamp (UTC)**: `2026-11-02T02:25:00Z`
- **GitHub Issue**: [#66](https://github.com/jmrenouard/api_executor/issues/66)
- **Branch**: `feat/issue-66-crypto-path-and-mcp-security-hardening`
- **Request**:
  - Harden cryptographic HMAC verification with constant-time comparison in `internal/plugins/native_crypto.go`.
  - Enforce strict directory boundary checks and path confinement in `internal/api/handlers.go` (`DownloadFileHandler`) to prevent sibling-directory prefix bypasses.
  - Fix residual inverted administrative authorization check in `internal/api/mcp_handlers.go` on `DELETE /api/v1/mcp/traces`, rejecting anonymous and non-admin callers with HTTP 403 Forbidden while allowing admin callers with HTTP 200 OK.
  - Add comprehensive unit tests covering HMAC match/mismatch/tampering, directory traversal and sibling path confinement, and MCP trace deletion authorization.
- **Changes**:
  - Updated [`internal/plugins/native_crypto.go`](../internal/plugins/native_crypto.go):
    - Imported `crypto/subtle`.
    - Updated `verify_hmac` action in `CryptoHashUtilityPlugin` to compare computed and expected HMAC digests using `subtle.ConstantTimeCompare([]byte(computed), []byte(expected)) == 1` to eliminate timing side-channels.
  - Created [`internal/plugins/native_crypto_test.go`](../internal/plugins/native_crypto_test.go):
    - Added `TestCryptoHashUtilityPlugin_VerifyHMAC_MatchingAndNonMatching` testing matching HMAC, uppercase hex HMAC, tampered single-byte mismatch, wrong-length mismatch, omitted expected HMAC, and missing required key.
    - Added `TestCryptoHashUtilityPlugin_HashStringAndDetect` testing multi-algorithm digest generation and hash length detection.
  - Updated [`internal/api/handlers.go`](../internal/api/handlers.go):
    - Enhanced `DownloadFileHandler` path confinement using `filepath.Rel(absSecureDir, absFilePath)` verifying that relative paths do not begin with `..` and are not absolute.
    - Added `baseWithSep` directory boundary prefix enforcement to prevent sibling directory prefix attacks (e.g. `/var/uploads_private`).
  - Updated [`internal/api/files_test.go`](../internal/api/files_test.go):
    - Added `TestDownloadFileHandler_DirectoryBoundaryAndSiblingConfinement` verifying valid file downloads, directory traversal path rejections (400/403), and sibling directory confinement.
  - Updated [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go):
    - Fixed residual inverted admin check on `DELETE /api/v1/mcp/traces` to strictly require `if p == nil || p.Type == "anonymous" || p.Role != auth.RoleAdmin`, returning HTTP 403 Forbidden with `"Admin role required to clear traces"`.
  - Updated [`internal/api/mcp_test.go`](../internal/api/mcp_test.go):
    - Updated step 5 to verify anonymous callers to `DELETE /api/v1/mcp/traces` are rejected with HTTP 403 Forbidden.
    - Added admin caller test in step 7 verifying that users with `RoleAdmin` successfully clear retained traces with HTTP 200 OK.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-033`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-030`.
- **Result**:
  - `internal/plugins` package test suite: 100% pass rate (71 tests passing, 86.5% statement coverage).
  - `internal/api` package test suite: 100% pass rate (129 tests passing, 90.7% statement coverage).
  - Full project test suite: 100% pass rate (332 passed in 10 packages).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #66.

### `ACT-032` — Replace Fake Mock Metrics with Genuine Errors in SRE Prometheus Scraper Plugin
- **Timestamp (UTC)**: `2026-11-02T02:05:00Z`
- **GitHub Issue**: [#64](https://github.com/jmrenouard/api_executor/issues/64)
- **Branch**: `fix/issue-64-sre-scraper-genuine-errors`
- **Request**:
  - Eliminate fake mock metric generation in `internal/plugins/native_sre.go` and replace with genuine error handling when Prometheus scrape endpoints are unreachable or fail.
  - When HTTP scrape fails or target is down, `PrometheusScraperPlugin` previously silently returned fake hardcoded Prometheus metrics (`api_executor_actions_total... 42`, `api_executor_heap_bytes 8452100`) while ignoring errors, masking real outages and violating system integrity and forensic honesty standards.
  - Return explicit, genuine errors when scrape HTTP requests fail (network errors, timeouts, DNS failures, or HTTP non-2xx status codes like 500 and 404).
  - Support optional mock mode only when explicitly requested via `allow_mock: true`, with authentic HTTP scraping and error propagation as the strict default.
  - Add comprehensive unit tests using `httptest.Server` verifying authentic scrapes, non-2xx failures, unreachable endpoints, opt-in mock behavior, and zero hardcoded fallback metrics.
- **Changes**:
  - Updated [`internal/plugins/native_sre.go`](../internal/plugins/native_sre.go):
    - Added `allow_mock` boolean parameter (default `"false"`) to `scrape_metrics`, `find_metric`, and `cardinality_check` plugin action metadata.
    - Updated `getMetricsContent` to return genuine descriptive errors (`fmt.Errorf("prometheus scrape failed for %s: %w", url, err)` and `fmt.Errorf("prometheus scrape returned non-2xx status code %d for %s", resp.StatusCode, url)`).
    - Removed unconditional silent fallback to fake mock metrics on network/HTTP failures; mock metrics are only provided if `allowMock` is explicitly `true`.
    - Updated `Execute` in `PrometheusScraperPlugin` to inspect and propagate errors returned by `getMetricsContent`, returning `Status: "error"`, `Error: err.Error()`, and the genuine `err`.
  - Created [`internal/plugins/native_sre_test.go`](../internal/plugins/native_sre_test.go):
    - Added `TestPrometheusScraperPlugin_Metadata` verifying ID, Kind, Category, Description, and `allow_mock` parameters across all actions.
    - Added `TestPrometheusScraperPlugin_RealScrapeSuccess` verifying authentic scrapes from live `httptest.Server` across `scrape_metrics`, `find_metric`, and `cardinality_check`.
    - Added `TestPrometheusScraperPlugin_UnreachableTargetGenuineError` verifying genuine error returns and zero fake mock metric leakage.
    - Added `TestPrometheusScraperPlugin_HTTP500GenuineError` and `TestPrometheusScraperPlugin_HTTP404GenuineError` asserting non-2xx error handling.
    - Added `TestPrometheusScraperPlugin_InvalidURLGenuineError` asserting error handling on malformed URL inputs.
    - Added `TestPrometheusScraperPlugin_ExplicitAllowMock` asserting opt-in mock behavior when `allow_mock` is `true` vs strict genuine error when `false`.
    - Added `TestPrometheusScraperPlugin_DirectContentParam` and `TestPrometheusScraperPlugin_UnknownAction`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-032`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-029`.
- **Result**:
  - Package test suite: 100% pass rate (`69 passed in 1 packages`).
  - Full project test suite: 100% pass rate (`329 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #64.

### `ACT-031` — Enable SQLite WAL Mode, Busy Timeout, and Connection Pool Limits
- **Timestamp (UTC)**: `2026-11-02T01:50:00Z`
- **GitHub Issue**: [#62](https://github.com/jmrenouard/api_executor/issues/62)
- **Branch**: `feat/issue-62-sqlite-wal-mode-and-pool-limits`
- **Request**:
  - In `internal/database/db.go`, default SQLite connection opening used rollback journaling (`DELETE`), zero busy timeout, and unconstrained connection pooling on `*sql.DB`. In multi-goroutine and concurrent HTTP environments, concurrent write operations or simultaneous readers and writers risk encountering `database is locked` or `busy` errors.
  - Implement SQLite WAL mode (`PRAGMA journal_mode=WAL;`), busy timeout (`PRAGMA busy_timeout=5000;`), synchronous NORMAL (`PRAGMA synchronous=NORMAL;`), and foreign keys enforcement (`PRAGMA foreign_keys=ON;`).
  - Implement connection pool limits on `*sql.DB`: `SetMaxOpenConns(1)`, `SetMaxIdleConns(1)`, `SetConnMaxLifetime(1*time.Hour)`.
  - Implement `BuildDSN` to augment SQLite connection strings with safe defaults while preserving custom overrides and `:memory:`.
  - Ensure thread-safe in-memory SQLite (`:memory:`) and CGO-disabled environments continue to function seamlessly without breaking any test suite.
  - Add comprehensive unit and concurrency tests in `internal/database/db_test.go` verifying pragma values, pool configuration, and concurrent access without lock errors.
- **Changes**:
  - Updated [`internal/database/db.go`](../internal/database/db.go):
    - Defined connection pool constants (`DefaultMaxOpenConns=1`, `DefaultMaxIdleConns=1`, `DefaultConnMaxLifetime=1h`, `DefaultBusyTimeoutMs=5000`).
    - Implemented `BuildDSN(dataSourceName string) string` augmenting DSN with `_journal_mode=WAL`, `_busy_timeout=5000`, `_synchronous=NORMAL`, and `_foreign_keys=ON`.
    - Implemented `ConfigurePool(db *sql.DB)` applying `SetMaxOpenConns(1)`, `SetMaxIdleConns(1)`, and `SetConnMaxLifetime(time.Hour)`.
    - Implemented `applyPragmas() error` executing WAL, busy timeout, synchronous NORMAL, and foreign keys ON pragmas.
    - Implemented `GetPragma(name string) (string, error)` for query inspection across file, in-memory, and mock databases.
    - Implemented connection pool inspection helpers (`PoolStats`, `MaxOpenConns`, `MaxIdleConns`, `ConnMaxLifetime`, `BusyTimeout`).
    - Updated `NewDB` to use `BuildDSN`, `ConfigurePool`, and `applyPragmas`.
    - Updated `Init` to apply pragmas and validate initialization.
  - Updated [`internal/database/db_test.go`](../internal/database/db_test.go):
    - Updated `mockSQLDriver` to handle `PRAGMA` statement execution and query inspection.
    - Added `TestBuildDSN` testing empty, `:memory:`, plain file, existing query parameters, and custom overrides.
    - Added `TestDatabaseConnectionPoolAndGetters` testing pool limits, stats, and nil receiver safety.
    - Added `TestDatabasePragmasAppliedAndQueryable` testing pragma execution and queries across SQL-backed, in-memory, and nil databases.
    - Added `TestConcurrentActionHistoryAccessInMemory` with 40 parallel reader and writer goroutines asserting zero errors and monotonic sorting.
    - Added `TestConcurrentActionHistoryAccessSQLBacked` with 40 parallel reader and writer goroutines asserting zero lock errors and monotonic sorting.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-031`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-028`.
- **Result**:
  - Package test suite: 100% pass rate (`12 passed in 1 packages`, 95.2% statement coverage).
  - Full project test suite: 100% pass rate (`320 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #62.

### `ACT-030` — Synchronize Command Slice Mutations and Enforce Admin Authorization on Preset and Plugin Mutations
- **Timestamp (UTC)**: `2026-11-02T01:30:00Z`
- **GitHub Issue**: [#60](https://github.com/jmrenouard/api_executor/issues/60)
- **Branch**: `fix/issue-60-preset-activation-concurrency-race`
- **Request**:
  - In `internal/api/presets_handlers.go`, `ActivatePresetsHandler` dynamically mutated `env.Config.Executor.Commands = core.MergeOSPresets(...)`. Concurrently, other request handler goroutines in `ExecuteCommandHandler` and `ListCommandsHandler` iterated over `env.Config.Executor.Commands` without mutex synchronization, causing a Go data race.
  - In `presets_handlers.go` (`ActivatePresetsHandler`), `handlers.go` (`TLSRenewHandler`), and `plugin_handlers.go` (`PluginDeclarativeRegisterHandler`), residual authorization checks used `if p.Type != "anonymous" && p.Role != auth.RoleAdmin`, allowing unauthenticated anonymous callers to bypass admin checks and perform administrative mutations.
  - Fix: Add `commandsMu sync.RWMutex` to `APIEnv` and provide thread-safe methods (`CommandsRLock`, `CommandsRUnlock`, `CommandsLock`, `CommandsUnlock`, `GetCommands`, `FindCommand`).
  - Fix: Protect command slice reads in `ExecuteCommandHandler` (`FindCommand`) and `ListCommandsHandler` (`GetCommands`), protect command slice writes in `ActivatePresetsHandler` (`env.commandsMu.Lock()`), and provide `initConfiguredActionMetricsLocked` to safely re-index Prometheus action metrics without deadlock.
  - Fix: Enforce `if p.Type == "anonymous" || p.Role != auth.RoleAdmin` across `ActivatePresetsHandler`, `TLSRenewHandler`, and `PluginDeclarativeRegisterHandler`, returning HTTP 403 Forbidden to anonymous callers.
  - Concurrency & Unit Tests: Add `TestConcurrentPresetActivationAndCommandExecution` in `internal/api/presets_test.go` asserting zero data races under heavy parallel activation, command listing, and execution, and update test assertions to verify strict admin enforcement.
- **Changes**:
  - Updated [`internal/api/handlers.go`](../internal/api/handlers.go): added `commandsMu sync.RWMutex` to `APIEnv`, thread-safe accessors (`CommandsRLock`, `CommandsRUnlock`, `CommandsLock`, `CommandsUnlock`, `GetCommands`, `FindCommand`), converted `ExecuteCommandHandler` to `FindCommand`, converted `ListCommandsHandler` to `GetCommands`, and enforced strict admin role check in `TLSRenewHandler`.
  - Updated [`internal/api/presets_handlers.go`](../internal/api/presets_handlers.go): enforced `if p.Type == "anonymous" || p.Role != auth.RoleAdmin` returning HTTP 403 Forbidden with audit logging, and wrapped `MergeOSPresets` and `initConfiguredActionMetricsLocked` in write lock (`commandsMu.Lock()`).
  - Updated [`internal/api/plugin_handlers.go`](../internal/api/plugin_handlers.go): enforced `if p.Type == "anonymous" || p.Role != auth.RoleAdmin` returning HTTP 403 Forbidden with audit logging in `PluginDeclarativeRegisterHandler`.
  - Updated [`internal/api/router.go`](../internal/api/router.go): split `initConfiguredActionMetrics` into thread-safe read-locked wrapper and `initConfiguredActionMetricsLocked`.
  - Updated test suites across [`internal/api/presets_test.go`](../internal/api/presets_test.go), [`internal/api/tls_test.go`](../internal/api/tls_test.go), [`internal/api/plugin_handlers_test.go`](../internal/api/plugin_handlers_test.go), [`internal/api/plugin_test.go`](../internal/api/plugin_test.go), and [`internal/api/web_console_test.go`](../internal/api/web_console_test.go) with anonymous 403 assertions, admin authentication, and concurrent race tests.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-030`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-027`.
- **Result**:
  - Package test suite: 100% pass rate (`128 passed in 1 packages`, statement coverage 90.8% in `internal/api`).
  - Full project test suite: 100% pass rate (`310 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #60.

### `ACT-029` — Prevent Anonymous Authentication Privilege Escalation on Administrative Endpoints
- **Timestamp (UTC)**: `2026-11-02T01:07:00Z`
- **GitHub Issue**: [#58](https://github.com/jmrenouard/api_executor/issues/58)
- **Branch**: `feat/issue-58-prevent-anonymous-privilege-escalation`
- **Request**:
  - In `internal/api/auth_handlers.go`, when `auth.require_auth: false` (default configuration), `resolvePrincipal` assigned `RoleAdmin` with wildcard scopes `["*"]` to anonymous requests.
  - In administrative handlers (`CreateUserHandler`, `DeleteUserHandler`, `CreatePATHandler`, `CreateServiceAccountHandler`, `RotateServiceAccountSecretHandler`, `DeleteServiceAccountHandler`), the authorization check was written as `if p.Type != "anonymous" && p.Role != auth.RoleAdmin`.
  - Because `p.Type` is `"anonymous"`, `p.Type != "anonymous"` evaluated to false, completely bypassing the forbidden check and allowing unauthenticated callers to create users, delete admin accounts, and issue credentials.
  - Fix: Update `resolvePrincipal` so anonymous callers are assigned `Role: auth.RoleViewer` with explicit non-admin operational scopes (`commands:read`, `commands:execute`, `plugins:read`, `plugins:execute`, `mcp:access`, `files:read`, `audit:read`) instead of `RoleAdmin` with wildcard scopes `["*"]`.
  - Fix: Update all administrative handlers in `internal/api/auth_handlers.go` to enforce `if p.Type == "anonymous" || p.Role != auth.RoleAdmin { writeJSONError(w, "Admin role required", http.StatusForbidden); return }` and forbid anonymous callers from issuing or revoking tokens (`AuthTokensHandler`).
  - Unit tests: Add `TestAnonymousPrivilegeEscalationPrevention` in `internal/api/auth_test.go` verifying that anonymous callers receive HTTP 403 Forbidden across all 8 administrative endpoints, that authenticated administrators can still perform all administrative lifecycle actions, and that all existing tests pass with 100% non-regression.
- **Changes**:
  - Updated [`internal/api/auth_handlers.go`](../internal/api/auth_handlers.go): in `resolvePrincipal`, assigned `Role: auth.RoleViewer` with operational scopes (no admin role, no `*` wildcard); in `AuthUsersHandler`, `AuthTokensHandler`, `AuthServiceAccountsHandler`, and `AuthServiceAccountRotateHandler`, enforced `if p.Type == "anonymous" || p.Role != auth.RoleAdmin` and rejected anonymous token issuance/revocation with HTTP 403 Forbidden.
  - Updated [`internal/api/auth_test.go`](../internal/api/auth_test.go): added `TestAnonymousPrivilegeEscalationPrevention` covering anonymous denial across user creation/update/deletion, PAT minting/revocation, service account creation/deletion/rotation, and admin success.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-029`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-026`.
- **Result**:
  - Package test suite: 100% pass rate (`127 passed in 1 packages`, statement coverage 91.0% in `internal/api`).
  - Full project test suite: 100% pass rate (`309 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #58.

### `ACT-028` — Enforce Authentication on Administrative File, Command Listing, and Audit/Log Endpoints
- **Timestamp (UTC)**: `2026-11-01T23:45:00Z`
- **GitHub Issue**: [#56](https://github.com/jmrenouard/api_executor/issues/56)
- **Branch**: `feat/issue-56-protect-file-audit-log-endpoints`
- **Request**:
  - Multiple sensitive endpoints bypassed authentication even when `auth.require_auth: true` was enabled: `ListFilesHandler` (`/api/v1/files`), `DownloadFileHandler` (`/api/v1/files/:filename`), and `ListCommandsHandler` (`/api/v1/commands`) in `internal/api/handlers.go`, and `AuditLogsHandler` (`/api/v1/audit/logs`), `AuditVerifyHandler` (`/api/v1/audit/verify`), `SystemLogsHandler` (`/api/v1/logs`), and `ActionHistoryHandler` (`/api/v1/history`) in `internal/api/audit_handlers.go`.
  - Protect all 7 endpoints by resolving principals (`p, err := env.resolvePrincipal(r)`) and returning HTTP 401 Unauthorized when authentication is required and caller is unauthenticated or credentials are invalid.
  - Preserve backward compatibility when `RequireAuth: false`.
  - Add comprehensive unit tests in `internal/api/` verifying HTTP 401 on unauthenticated calls, HTTP 200 on authenticated calls, and backward compatibility.
- **Changes**:
  - Updated [`internal/api/handlers.go`](../internal/api/handlers.go): added principal resolution and `RequireAuth` authentication check to `ListFilesHandler`, `DownloadFileHandler`, and `ListCommandsHandler`.
  - Updated [`internal/api/audit_handlers.go`](../internal/api/audit_handlers.go): added principal resolution and `RequireAuth` authentication check to `AuditLogsHandler`, `AuditVerifyHandler`, `SystemLogsHandler`, and `ActionHistoryHandler`.
  - Added [`internal/api/endpoint_auth_test.go`](../internal/api/endpoint_auth_test.go): comprehensive unit tests verifying 401 Unauthorized on unauthenticated requests and invalid tokens when `RequireAuth: true`, 200 OK on authenticated requests with Bearer and X-API-Token credentials, backward compatibility when `RequireAuth: false`, and nil `AuthManager` handling.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-028`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-025`.
- **Result**:
  - Package test suite: 100% pass rate (`126 passed in 1 packages`, statement coverage 90.3% in `internal/api`).
  - Full project test suite: 100% pass rate (`308 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #56.

### `ACT-027` — Normalize Prometheus Metric Route Paths to Prevent Cardinality Explosion DoS
- **Timestamp (UTC)**: `2026-11-01T23:35:00Z`
- **GitHub Issue**: [#54](https://github.com/jmrenouard/api_executor/issues/54)
- **Branch**: `fix/issue-54-prometheus-path-cardinality-bounds`
- **Request**:
  - In `internal/api/router.go`, raw `r.URL.Path` was passed directly into `httpRequestsTotal` and `httpRequestDuration` Prometheus metric labels.
  - Variable path parameters (such as `/api/v1/files/:filename`, `/api/v1/mcp/traces/:trace_id`) and random 404 paths caused unbounded metric time series creation, exposing the server to memory exhaustion DoS.
  - Implement route path normalization `normalizeMetricPath(path string) string` collapsing dynamic paths and unrecognized/random paths to `"other"`, while preserving known static paths.
  - Add comprehensive unit tests in `internal/api/router_test.go` asserting dynamic routes collapse to templates, random paths collapse to `"other"`, and no unbounded series are created.
- **Changes**:
  - Updated [`internal/api/router.go`](../internal/api/router.go): added `knownStaticPaths` lookup set, added `normalizeMetricPath` collapsing dynamic routes (`/api/v1/files/:filename`, `/api/v1/mcp/traces/:trace_id`), swagger documentation paths (`/swagger`), and unrecognized/random paths (`"other"`), while preserving recognized static paths and trimming redundant trailing slashes; integrated `normalizeMetricPath` into `prometheusMiddleware`; added `ResetHTTPMetrics()` helper for test isolation.
  - Added [`internal/api/router_test.go`](../internal/api/router_test.go): added `TestNormalizeMetricPath` table-driven test covering dynamic, static, trailing slash, and random paths; added `TestPrometheusMetricDynamicRouteNormalization` asserting Prometheus labels collapse to templates; added `TestPrometheusMetricPathCardinalityBounding` verifying 50+ random fuzz paths collapse under single `"other"` label without creating individual series in the Prometheus registry; added `TestPrometheusMetricStaticRoutesPreserved`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-027`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-024` under `Errors & Bugs Encountered`.
- **Result**:
  - Package test suite: 100% pass rate (`94 passed in 1 packages`, statement coverage 83.9% in `internal/api`).
  - Full project test suite: 100% pass rate (`276 passed in 10 packages`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #54.

### `ACT-026` — Add HTTP Server Timeouts and Graceful OS Signal Shutdown
- **Timestamp (UTC)**: `2026-11-01T23:25:00Z`
- **GitHub Issue**: [#52](https://github.com/jmrenouard/api_executor/issues/52)
- **Branch**: `feat/issue-52-http-timeouts-and-graceful-shutdown`
- **Request**:
  - Configure `ReadHeaderTimeout` (5s), `ReadTimeout` (15s), `WriteTimeout` (30s), and `IdleTimeout` (60s) on `http.Server` in `buildHTTPServer` to mitigate Slowloris resource exhaustion attacks.
  - Implement OS signal trapping (`os.Interrupt`, `syscall.SIGTERM`) via `signal.NotifyContext` in `runServer`, execute listeners in a separate goroutine, and trigger graceful shutdown via `srv.Shutdown` with a 10-second timeout context while cleanly handling `http.ErrServerClosed`.
  - Add unit tests verifying configured timeouts and graceful termination behavior on context cancellation and real HTTP listeners.
- **Changes**:
  - Updated [`cmd/server/main.go`](../cmd/server/main.go): configured Slowloris protection timeouts on `http.Server` in `buildHTTPServer`; implemented `signal.NotifyContext` signal trapping in `runServer` delegating to `runServerWithContext`; managed listener goroutine and graceful termination via `srv.Shutdown` with 10s context timeout; preserved subsystem cleanup on server exit.
  - Updated [`cmd/server/main_test.go`](../cmd/server/main_test.go): asserted timeouts on `httpsSrv` and `httpSrv` in `TestResolveConfigPathAndInitializeServerEnv`; added `TestBuildHTTPServer_TimeoutsConfigured`, `TestRunServerWithContext_GracefulShutdown`, and `TestRunServerWithContext_RealListenerGracefulShutdown`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-023` under `Errors & Bugs Encountered`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-026`.
- **Result**:
  - Package test suite: 100% pass rate (`7 passed in 1 packages`, statement coverage 82.3% in `cmd/server`).
  - Full project test suite: 100% pass rate (`221 passed in 10 packages` + `65 passed in tests/e2e`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #52.

### `ACT-025` — Mount All 24 Built-In Native Plugins in Production Server Runtime
- **Timestamp (UTC)**: `2026-11-01T23:05:00Z`
- **GitHub Issue**: [#50](https://github.com/jmrenouard/api_executor/issues/50)
- **Branch**: `feat/issue-50-mount-native-plugins-production`
- **Request**:
  - Mount all 24 built-in native Go plugins across all 10 operational domains in production server runtime (`cmd/server/main.go`) by calling `plugins.RegisterDefaultNativePlugins(pluginRegistry, db, config.Plugins.MaxQueryRows)` when `config.Plugins.Enabled` is true.
  - Verify that when plugins are disabled (`plugins.enabled: false`), the registry is empty.
  - Support granular toggling of `db-exposure` and `sys-diagnostics` via `enable_db_exposure` and `enable_sys_diagnostics`.
  - Add comprehensive unit tests in `cmd/server/main_test.go` asserting all 24 native plugins and 10 operational domains are mounted with valid actions and metadata.
- **Changes**:
  - Updated [`cmd/server/main.go`](../cmd/server/main.go): switched initial registry creation to `plugins.NewEmptyRegistry()`, invoked `plugins.RegisterDefaultNativePlugins(pluginRegistry, db, config.Plugins.MaxQueryRows)` when `config.Plugins.Enabled` is true, logged plugin mount telemetry, and handled unregistration of `db-exposure` and `sys-diagnostics` when feature flags are disabled.
  - Updated [`cmd/server/main_test.go`](../cmd/server/main_test.go): asserted presence of all 24 native plugins in `TestResolveConfigPathAndInitializeServerEnv`, added `TestInitializeServerEnv_All24NativePluginsMounted` asserting all 24 native IDs and all 10 operational categories, added `TestInitializeServerEnv_PluginsDisabled` verifying 0 plugins when disabled, and added `TestInitializeServerEnv_FeatureFlagToggles`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): added `RCA-022` under `Errors & Bugs Encountered`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-025`.
- **Result**:
  - Package test suite: 100% pass rate (`4 passed in 1 packages`, statement coverage 82.4% in `cmd/server`).
  - Full project test suite: 100% pass rate (`218 passed in 10 packages` + `65 passed in tests/e2e`).
  - Pull Request opened and merged to `main` with atomic commit closing Issue #50.

### `ACT-024` — Prevent Destructive Deletion of docs Directory in make clean
- **Timestamp (UTC)**: `2026-11-01T22:50:00Z`
- **GitHub Issue**: [#48](https://github.com/jmrenouard/api_executor/issues/48)
- **Branch**: `fix/issue-48-make-clean-docs-safety`
- **Request**:
  - Replace destructive `rm -rf ./docs` in `Makefile` clean target with targeted cleanup of generated swagger files only (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`) to prevent deletion of living governance registers, architecture docs, and brand assets.
- **Changes**:
  - Updated [`Makefile`](../Makefile): modified `clean` target to replace `rm -rf ./docs` with `rm -f docs/docs.go docs/swagger.json docs/swagger.yaml`.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): added `RCA-021` under `Errors & Bugs Encountered`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-024`.
- **Result**:
  - Full test suite: 100% pass rate (`215 passed in 10 packages`), verified all packages compile cleanly and pass.
  - Pull Request opened and merged to `main` with atomic commit closing Issue #48.

### `ACT-023` — 300+ Plugins Ecosystem Final Verification, Live Playwright E2E Validation, and Comprehensive Documentation
- **Timestamp (UTC)**: `2026-10-27T04:35:00Z`
- **GitHub Issue**: [#46](https://github.com/jmrenouard/api_executor/issues/46)
- **Branch**: `docs/issue-46-ecosystem-final-verification-playwright`
- **Request**:
  - Full automated verification across all 10 packages (`go test -count=1 -cover ./...`) asserting 100% pass and >= 80% statement coverage across all packages.
  - 100% pass on all 65 opaque-box E2E tests (`go test -v ./tests/e2e/...`).
  - Live Playwright browser validation of Web Console Tab 5 in `web/static/index.html`:
    - Start server on test port 8089.
    - Assert catalog loads with >= 300 plugins (actual: 306).
    - Test category filtering across all 10 operational domains (`SysAdmin`, `NetOps`, `SecOps`, `ContainerOps`, `Kubernetes`, `DataOps`, `DevOps`, `SRE`, `AIOps`, `WebUtils`).
    - Test keyword search, type toggles (`All`, `Native`, `Declarative`), pagination across 31 pages, dynamic parameter form generation, two-way JSON synchronization, and real API action execution.
  - Update `README.md` documenting the 300+ plugins ecosystem across 10 operational domains, recursive discovery, query parameter filtering, MCP catalog resource, and Web Console Tab 5.
  - Update `docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md` (recorded `RCA-020` and updated `APP-008`), and `PROJECT.md` (marked M4 & M5 as `DONE`).
- **Changes**:
  - Updated [`PROJECT.md`](../PROJECT.md): marked Milestones M4 and M5 as `DONE`.
  - Updated [`README.md`](../README.md):
    - Documented 300+ plugins ecosystem across 10 operational domains (305 registered plugins: 24 native pure-Go plugins + 281 declarative YAML manifests).
    - Added domain breakdown table with native and declarative counts for each domain.
    - Documented recursive discovery across `plugins/<domain>/` subdirectories with domain fallback categorization.
    - Documented multi-attribute query parameter filtering (`?category=...&q=...&type=...`) on `GET /api/v1/plugins`.
    - Documented MCP Meta-Tool Pattern (`execute_plugin` meta-tool and `executor://plugins/catalog` resource).
    - Documented Web Console Tab 5 Master-Detail features (search, domain pills, pagination, dynamic typed forms, execution telemetry).
    - Updated repository layout tree and REST API summary table.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-020` (headless browser verification and self-signed TLS certificate policy) and updated `APP-008`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md): recorded `ACT-023`.
- **Result**:
  - Full test suite: 100% pass rate (`293 passed in 10 packages`), statement coverage >= 80% on all packages (`api`: 90.7%, `audit`: 95.5%, `auth`: 94.3%, `core`: 88.2%, `database`: 96.2%, `mcp`: 94.2%, `plugins`: 86.3%).
  - Full E2E test suite: 100% pass rate (`65 passed in 1 packages`).
  - Playwright browser test: 100% verified (306 plugins, all 10 domain filters 100% match, search, type toggles, pagination, dynamic form & execution validated). Merged to `main` in PR [#47](https://github.com/jmrenouard/api_executor/pull/47) (commit `a93013f`).

### `ACT-022` — Web Console Tab 5 Catalog Search, Filtering, Pagination, Dynamic Parameter Forms, and MCP Verification
- **Timestamp (UTC)**: `2026-10-27T03:32:00Z`
- **GitHub Issue**: [#44](https://github.com/jmrenouard/api_executor/issues/44)
- **Branch**: `feat/issue-44-web-console-tab5-catalog`
- **Request**:
  - Upgrade Tab 5 (`Plugins & SQL Explorer`) of the Pure Web Administration Console in `web/static/index.html` to handle 300+ plugins with instant client-side search, 10 domain category pills, type filter, pagination (10-12 per page), dynamic parameter forms with typed input controls and raw JSON toggle, execution telemetry viewer, and preserved read-only SQL Explorer and declarative spec registration subviews.
  - Verify MCP server resource `executor://plugins/catalog` exposure and `execute_plugin` meta-tool execution with 300+ plugins.
  - Add comprehensive unit and integration tests across `internal/api/` and `internal/mcp/` asserting Web UI and MCP catalog capabilities.
- **Changes**:
  - Updated [`web/static/index.html`](../web/static/index.html):
    - Redesigned Tab 5 into a responsive Master-Detail layout with top-level subview navigation (`Plugin Catalog & Runner`, `Read-Only SQL Explorer`, `Register Declarative Spec`).
    - Added instant client-side search input bar (`x-model="pluginSearchQuery"`) matching ID, Name, Description, Category, and Action names.
    - Added category filter pills for all 10 operational domains (`SysAdmin`, `NetOps`, `SecOps`, `ContainerOps`, `Kubernetes`, `DataOps`, `DevOps`, `SRE`, `AIOps`, `WebUtils`) plus `All` with active pill styling and per-domain plugin count badges.
    - Added plugin type toggle filter (`All`, `Native`, `Declarative`) with active badges.
    - Implemented client-side pagination (10 plugins/page) with Prev/Next buttons, page indicators, and total count display (`Showing X-Y of Z plugins`).
    - Built selected plugin detail view displaying ID, Name, Category badge, Type badge, Version, and Description.
    - Implemented Dynamic Parameter Form Generator: dynamically renders typed input fields for booleans (switch toggle), integers (number input), and strings with default value placeholders, parameter descriptions, and validation pattern hints; included toggle for Raw JSON input mode with two-way reactive state sync.
    - Added execute button calling `executePlugin()` via `POST /api/v1/plugins/execute` with bearer token authentication.
    - Added formatted execution telemetry result viewer displaying uppercase status badge, duration in milliseconds, timed-out warning, formatted output, and error diagnostics.
    - Preserved guarded read-only SQL Explorer (`db-exposure`) and runtime declarative spec registration (`/api/v1/plugins/declarative`) in dedicated subviews.
  - Updated [`internal/api/web_console_test.go`](../internal/api/web_console_test.go):
    - Added `TestWebAdministrationConsole_Tab5_CatalogSearchFilteringPaginationAndForms` validating all Tab 5 reactive state bindings, layout markers, category pills, dynamic form elements, and end-to-end plugin execution via API token.
  - Updated [`internal/mcp/server_test.go`](../internal/mcp/server_test.go):
    - Added `TestMCPServer_ResourcePluginsCatalog_300PlusPlugins` asserting that `executor://plugins/catalog` resource returns `>= 300` plugins across all 10 domains with `>= 28` plugins per domain, and validating `execute_plugin` meta-tool execution for native and database plugins, error handling for unknown plugins/actions, and RBAC authorization denial.
  - Updated [`docs/RCA_REGISTER.md`](RCA_REGISTER.md): recorded `RCA-019` (dynamic form parameter type coercion and two-way sync) and `IDEA-006` (virtualized catalog scrolling for >1,000 plugins).
- **Result**:
  - 100% test pass rate across all 10 packages (`227 passed in 10 packages`, `65 passed in 1 packages` for E2E tests); statement coverage: `internal/api` at 89.9%, `internal/mcp` at 94.2%, `internal/plugins` at 86.3%. Merged to `main` in PR [#45](https://github.com/jmrenouard/api_executor/pull/45) (commit `9d5cc7d`).


### `ACT-021` — Applications, Data, and AIOps Declarative Plugin Packs (140 Plugins Across 5 Domains)
- **Timestamp (UTC)**: `2026-10-27T02:35:00Z`
- **GitHub Issue**: [#42](https://github.com/jmrenouard/api_executor/issues/42)
- **Branch**: `feat/issue-42-apps-data-aiops-packs`
- **Request**:
  - Deliver 140 production-grade declarative YAML plugins across 5 domains (dataops, devops, sre, aiops, webutils) with zero shell execution and strict parameter validation, update `TestLoadDeclarativeDirectory_AllDeclarativePlugins` in `internal/plugins/plugins_test.go` to assert all 281 declarative plugins loaded with 0 duplicate IDs and exact category distribution (10 categories of 28 plugins, plus 1 General), and verify 100% test pass rate with >= 80% coverage in `internal/plugins`.
- **Changes**:
  - Created 28 declarative YAML plugins under `plugins/dataops/`: `sqlite-integrity-check`, `sqlite-schema-dump`, `sqlite-db-size`, `postgres-ping`, `postgres-version`, `postgres-db-sizes`, `postgres-conn-stats`, `postgres-lock-monitor`, `postgres-repl-lag`, `mysql-ping`, `mysql-status`, `mysql-processlist`, `mysql-db-sizes`, `mysql-innodb-status`, `redis-ping`, `redis-info-summary`, `redis-info-memory`, `redis-dbsize`, `redis-slowlog`, `redis-client-list`, `mongo-ping`, `mongo-server-status`, `mongo-db-stats`, `elastic-health`, `elastic-indices`, `backup-tar-verify`, `backup-gzip-test`, and `backup-checksum-match`.
  - Created 28 declarative YAML plugins under `plugins/devops/`: `git-status`, `git-branch-info`, `git-recent-commits`, `git-tag-list`, `git-remote-audit`, `git-diff-summary`, `git-stash-list`, `git-submodule-status`, `golang-version`, `golang-env`, `golang-mod-verify`, `golang-vet-check`, `nodejs-npm-version`, `npm-audit-summary`, `npm-outdated-deps`, `python-pip-list`, `python-pip-check`, `rust-cargo-version`, `cargo-check`, `maven-version`, `gradle-version`, `make-dry-run`, `shellcheck-script`, `yamllint-file`, `jsonlint-file`, `dockerfile-hadolint`, `ci-github-actions`, and `ci-runner-status`.
  - Created 28 declarative YAML plugins under `plugins/sre/`: `prom-scrape-endpoint`, `prom-metric-grep`, `prom-query-instant`, `prom-targets-health`, `prom-alert-rules`, `prom-alertmanager-alerts`, `loki-query-labels`, `loki-query-instant`, `otel-collector-health`, `jaeger-sampling-strategy`, `slo-http-latency`, `slo-error-budget`, `log-error-rate`, `log-tail-grep`, `log-rotate-status`, `finops-disk-reclaim`, `finops-log-sizes`, `finops-cache-sizes`, `finops-core-dumps`, `sys-oom-events`, `sys-context-switches`, `sys-disk-latency`, `network-drop-stats`, `tcp-retrans-stats`, `file-descriptor-leak`, `thread-exhaustion`, `ntp-drift-check`, and `synthetic-endpoint-check`.
  - Created 28 declarative YAML plugins under `plugins/aiops/`: `nvidia-smi-summary`, `nvidia-smi-utilization`, `nvidia-smi-temp-power`, `nvidia-smi-processes`, `rocm-smi-status`, `cuda-version`, `ollama-list-models`, `ollama-ps-running`, `ollama-version`, `vllm-health-check`, `vllm-models-endpoint`, `tgi-health-check`, `mcp-server-ping`, `mcp-tools-list`, `mcp-resources-list`, `mcp-prompts-list`, `huggingface-cache-list`, `huggingface-cache-scan`, `gguf-file-inspect`, `safetensors-header`, `milvus-health`, `qdrant-health`, `chroma-heartbeat`, `weaviate-meta`, `dataset-jsonl-count`, `dataset-head-sample`, `onnx-model-check`, and `triton-server-ready`.
  - Created 28 declarative YAML plugins under `plugins/webutils/`: `http-status-code`, `http-headers-dump`, `http-ssl-cipher`, `http-content-length`, `http-redirect-trace`, `crypto-sha256-file`, `crypto-sha512-file`, `crypto-md5-file`, `crypto-x509-cert-info`, `crypto-x509-fingerprint`, `crypto-x509-verify`, `crypto-rsa-key-check`, `crypto-csr-inspect`, `crypto-jwt-header`, `crypto-jwt-payload`, `base64-encode-text`, `base64-decode-text`, `json-pretty-format`, `json-key-extract`, `yaml-to-json`, `archive-tar-list`, `archive-zip-list`, `archive-gzip-size`, `diff-files-unified`, `text-wc-stats`, `text-sort-unique`, `uuid-generate`, and `epoch-timestamp-convert`.
  - Updated [`internal/plugins/declarative.go`](../internal/plugins/declarative.go): added path traversal rejection (`../` and `..\`) during parameter resolution, mapped `webutils` to `WebUtils`.
  - Updated [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go): updated `TestLoadDeclarativeDirectory_AllDeclarativePlugins` asserting all 281 declarative plugins loaded with 0 duplicate IDs and exact category distribution (10 categories of 28 plugins each + 1 General).
  - Updated [`internal/plugins/m2_adversarial_security_test.go`](../internal/plugins/m2_adversarial_security_test.go), [`internal/plugins/m2_stress_challenge_test.go`](../internal/plugins/m2_stress_challenge_test.go), and [`internal/api/m2_stress_challenge_test.go`](../internal/api/m2_stress_challenge_test.go) to support growing declarative catalog beyond 141 plugins.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - 100% test pass rate across all 10 packages (`213 passed in 10 packages`, `65 passed in 1 packages` for E2E tests); `internal/plugins` statement coverage at 86.3%; exactly 281 declarative plugins loaded with 0 duplicate IDs; 0 unsafe shell interpolations. Merged to `main` in PR [#43](https://github.com/jmrenouard/api_executor/pull/43) (commit `643a1e8`).


### `ACT-020` — Infrastructure and Systems Declarative Plugin Packs (140 Plugins Across 5 Domains)
- **Timestamp (UTC)**: `2026-10-27T02:00:00Z`
- **GitHub Issue**: [#40](https://github.com/jmrenouard/api_executor/issues/40)
- **Branch**: `feat/issue-40-infra-declarative-packs`
- **Request**:
  - Implement 140 functional declarative YAML plugins across 5 infrastructure domains (28 plugins each in `plugins/sysadmin/`, `plugins/netops/`, `plugins/secops/`, `plugins/containerops/`, and `plugins/kubernetes/`) with strict parameter validation and zero unsafe shell interpolation, add unit verification in `internal/plugins/plugins_test.go` confirming 141 declarative plugins loaded with 0 duplicate IDs, and pass all unit and E2E tests.
- **Changes**:
  - Created 28 declarative YAML plugins under `plugins/sysadmin/`: `sys-os-release`, `sys-uptime`, `sys-cpu-info`, `sys-mem-info`, `sys-disk-usage`, `sys-block-devices`, `sys-io-stats`, `sys-vmstat`, `sys-process-list`, `sys-process-tree`, `sys-process-inspect`, `sys-open-files`, `sys-systemd-units`, `sys-service-status`, `sys-service-failed`, `sys-dmesg-errors`, `sys-journal-recent`, `sys-pci-devices`, `sys-usb-devices`, `sys-kernel-modules`, `sys-sysctl-params`, `sys-ulimits`, `sys-cron-jobs`, `sys-swap-usage`, `sys-ipc-status`, `sys-entropy-check`, `sys-time-sync`, and `sys-thermal-sensors`.
  - Created 28 declarative YAML plugins under `plugins/netops/`: `net-interface-status`, `net-ip-addresses`, `net-route-table`, `net-arp-cache`, `net-socket-summary`, `net-tcp-listening`, `net-established-conns`, `net-ping-probe`, `net-traceroute`, `net-dns-lookup`, `net-dns-mx-lookup`, `net-dns-reverse`, `net-whois-query`, `net-iptables-rules`, `net-nftables-rules`, `net-ufw-status`, `net-firewalld-zones`, `net-ethtool-stats`, `net-tcpdump-sample`, `net-conntrack-table`, `net-curl-head`, `net-curl-timing`, `net-ssl-cert-fetch`, `net-ssl-expiry`, `net-bgp-summary`, `net-wireguard-status`, `net-bridge-interfaces`, and `net-bandwidth-iperf`.
  - Created 28 declarative YAML plugins under `plugins/secops/`: `sec-auth-failures`, `sec-sudo-audit`, `sec-passwd-users`, `sec-empty-passwords`, `sec-sudoers-config`, `sec-suid-binaries`, `sec-world-writable`, `sec-unowned-files`, `sec-ssh-config`, `sec-ssh-authorized-keys`, `sec-listening-exposure`, `sec-apparmor-status`, `sec-selinux-status`, `sec-selinux-denials`, `sec-chkrootkit-scan`, `sec-rkhunter-check`, `sec-lynis-audit`, `sec-pam-config`, `sec-login-defs`, `sec-shared-memory-perms`, `sec-kernel-taint`, `sec-core-dumps`, `sec-grub-permissions`, `sec-cron-permissions`, `sec-history-leak`, `sec-certificate-store`, `sec-auditd-status`, and `sec-vulnerability-pkg`.
  - Created 28 declarative YAML plugins under `plugins/containerops/`: `docker-info`, `docker-ps-active`, `docker-ps-all`, `docker-inspect-container`, `docker-container-stats`, `docker-container-logs`, `docker-container-top`, `docker-image-list`, `docker-image-history`, `docker-volume-list`, `docker-volume-inspect`, `docker-network-list`, `docker-network-inspect`, `docker-system-df`, `docker-compose-config`, `docker-compose-ps`, `containerd-crictl-pods`, `containerd-crictl-ps`, `containerd-crictl-images`, `containerd-crictl-stats`, `podman-version`, `podman-ps`, `podman-pod-list`, `container-restart-audit`, `container-health-check`, `container-dangling-images`, `container-security-opts`, and `container-port-bindings`.
  - Created 28 declarative YAML plugins under `plugins/kubernetes/`: `k8s-cluster-info`, `k8s-version`, `k8s-node-summary`, `k8s-node-describe`, `k8s-top-nodes`, `k8s-top-pods`, `k8s-pod-list`, `k8s-pod-describe`, `k8s-pod-logs`, `k8s-pod-restarts`, `k8s-deployments`, `k8s-statefulsets`, `k8s-daemonsets`, `k8s-services`, `k8s-endpoints`, `k8s-ingress`, `k8s-pvc-status`, `k8s-pv-status`, `k8s-configmaps`, `k8s-secrets-list`, `k8s-events-warning`, `k8s-namespaces`, `k8s-crds`, `k8s-hpa-status`, `k8s-api-resources`, `helm-list-releases`, `helm-release-status`, and `helm-release-history`.
  - Updated [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go): added `TestLoadDeclarativeDirectory_AllDeclarativePlugins` asserting all 141 declarative plugins (140 new + 1 baseline `network-security-audit`) load cleanly with 0 duplicate IDs and valid action metadata.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - 100% test pass rate across all 10 packages (`200 passed in 10 packages`, `65 passed in 1 packages` for E2E tests); `internal/plugins` statement coverage at 86.3%; exactly 141 declarative plugins loaded with 0 duplicate IDs; 0 unsafe shell interpolations.


### `ACT-019` — Harden Plugin Type Filtering, Declarative Register Metadata, and Native Crypto Error Handling
- **Timestamp (UTC)**: `2026-10-27T01:18:00Z`
- **GitHub Issue**: [#38](https://github.com/jmrenouard/api_executor/issues/38)
- **Branch**: `fix/issue-38-m1-remediation`
- **Request**:
  - Apply fixes for ListFiltered type fail-open on unrecognized types, declarative register handler metadata omission, http-latency-probe nil pointer check on malformed URLs, and jwt-token-inspector JSON unmarshal validation and nbf constraint evaluation.
- **Changes**:
  - Updated [`internal/plugins/plugin.go`](../internal/plugins/plugin.go): replaced cascading `if` checks with `switch pluginType` and `default: continue` to drop plugins when an unrecognized or invalid type is queried.
  - Updated [`internal/api/plugin_handlers.go`](../internal/api/plugin_handlers.go): populated `Type: declPlugin.Type()` and `Category: declPlugin.Category()` on returned `PluginInfo` in `PluginDeclarativeRegisterHandler`.
  - Updated [`internal/plugins/native_crypto.go`](../internal/plugins/native_crypto.go): added `http.NewRequestWithContext` error checking in `inspect_headers` and `ssl_redirect_check` in `http-latency-probe` returning `status: "error"` gracefully; added explicit `json.Unmarshal` error checks and null guards in `inspect_header`, `decode_claims`, and `verify_validity` in `jwt-token-inspector`, and evaluated `nbf` time constraint.
  - Updated [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go): added non-regression unit tests `TestRegistry_ListFiltered_InvalidTypeDropsAll`, `TestHTTPLatencyProbe_MalformedURLs`, and `TestJWTTokenInspector_ValidationAndMalformedPayloads`.
  - Updated [`internal/api/plugin_handlers_test.go`](../internal/api/plugin_handlers_test.go): added `type=bogus-type` empty result assertion and `TestPluginDeclarativeRegisterHandlerMetadataCompleteness`.
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - 100% test pass rate across all 10 packages (`199 passed in 10 packages`, `65 passed in 1 packages` for E2E tests); statement coverage: `internal/plugins` at 86.3% and `internal/api` at 89.9%; zero nil-pointer panics on malformed URLs; invalid filter types drop plugins correctly without failing open; declarative plugin registration returns complete type and category metadata; malformed JWT payloads rejected with status error.


### `ACT-017` — Core Recursive Plugin Engine, Category Metadata Filtering, and 24 Native Go Plugins
- **Timestamp (UTC)**: `2026-10-27T00:15:00Z`
- **GitHub Issue**: [#34](https://github.com/jmrenouard/api_executor/issues/34)
- **Branch**: `feat/issue-34-core-engine-and-native-plugins`
- **Request**:
  - Implement recursive declarative directory loader with category inference in `internal/plugins/declarative.go`, extend `Plugin` and `PluginInfo` with `Category` and `Type` metadata, add duplicate ID rejection and filtered listing in `internal/plugins/plugin.go`, enrich `PluginsListHandler` in `internal/api/plugin_handlers.go` with `category`/`domain`, `q`, and `type` query parameter filtering, implement 24 pure Go native plugins across all 10 operational domains with zero CGO dependencies in `internal/plugins/native_*.go`, and verify with >= 80% test coverage.
- **Changes**:
  - Created [`internal/plugins/helpers.go`](../internal/plugins/helpers.go), [`internal/plugins/builtin.go`](../internal/plugins/builtin.go), [`internal/plugins/native_system.go`](../internal/plugins/native_system.go), [`internal/plugins/native_net.go`](../internal/plugins/native_net.go), [`internal/plugins/native_secops.go`](../internal/plugins/native_secops.go), [`internal/plugins/native_container.go`](../internal/plugins/native_container.go), [`internal/plugins/native_k8s.go`](../internal/plugins/native_k8s.go), [`internal/plugins/native_dataops.go`](../internal/plugins/native_dataops.go), [`internal/plugins/native_devops.go`](../internal/plugins/native_devops.go), [`internal/plugins/native_sre.go`](../internal/plugins/native_sre.go), [`internal/plugins/native_aiops.go`](../internal/plugins/native_aiops.go), [`internal/plugins/native_crypto.go`](../internal/plugins/native_crypto.go), and [`internal/api/plugin_handlers_test.go`](../internal/api/plugin_handlers_test.go).
  - Updated [`internal/plugins/declarative.go`](../internal/plugins/declarative.go), [`internal/plugins/plugin.go`](../internal/plugins/plugin.go), [`internal/plugins/sys_diagnostics.go`](../internal/plugins/sys_diagnostics.go), [`internal/plugins/db_exposure.go`](../internal/plugins/db_exposure.go), [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go), [`internal/api/plugin_handlers.go`](../internal/api/plugin_handlers.go), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - Full test suite passing across all 10 packages (`145 passed in 10 packages`); statement coverage on modified packages: `internal/plugins` at 85.9% and `internal/api` at 89.3% (well exceeding the 80% minimum threshold); all 24 native plugins registered and executing real logic; duplicate registration prevention and filtering verified.

### `ACT-018` — Author Comprehensive E2E Opaque-Box Test Suite (Tiers 1-4) and Test Infrastructure
- **Timestamp (UTC)**: `2026-10-27T01:05:00Z`
- **GitHub Issue**: [#35](https://github.com/jmrenouard/api_executor/issues/35)
- **Branch**: `test/issue-35-e2e-testing-track`
- **Request**:
  - Design E2E test infrastructure and document it in `TEST_INFRA.md` following the 4-tier methodology (Tier 1: Feature Coverage >= 5 tests/feat; Tier 2: Boundary & Corner Cases; Tier 3: Cross-Feature Combinations; Tier 4: Real-World Application Scenarios), author comprehensive opaque-box test suites in `tests/e2e/` testing through public HTTP endpoints (`GET /api/v1/plugins`, `POST /api/v1/plugins/execute`, `POST /api/v1/mcp`, `/api/v1/audit/*`, `/metrics`), verify with `go test -v ./tests/e2e/...`, and publish `TEST_READY.md`.
- **Changes**:
  - Added [`TEST_INFRA.md`](../TEST_INFRA.md), [`TEST_READY.md`](../TEST_READY.md), [`tests/e2e/setup_test.go`](../tests/e2e/setup_test.go), [`tests/e2e/tier1_feature_test.go`](../tests/e2e/tier1_feature_test.go), [`tests/e2e/tier2_boundary_test.go`](../tests/e2e/tier2_boundary_test.go), [`tests/e2e/tier3_cross_feature_test.go`](../tests/e2e/tier3_cross_feature_test.go), and [`tests/e2e/tier4_real_world_test.go`](../tests/e2e/tier4_real_world_test.go).
  - Updated [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md) and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - 65/65 E2E opaque-box tests passing 100% across all 4 tiers (`go test -v ./tests/e2e/...`); full repository test suite passing 138/138 tests across 10 packages (`go test -count=1 -cover ./...`).

### `ACT-016` — Audit All RBAC Credential Mutations, Surface `401`/`403` Feedback in Web Console, and Raise `cmd/server` Coverage Above 80%
- **Timestamp (UTC)**: `2026-10-26T22:42:00Z`
- **GitHub Issue**: [#32](https://github.com/jmrenouard/api_executor/issues/32)
- **Branch**: `fix/issue-32-web-console-rbac-feedback-and-server-coverage`
- **Request**:
  - Record SHA-256 audit events (`user.update`, `user.delete`, `token.revoke`, `service_account.delete`, `service_account.rotate`) in `internal/api/auth_handlers.go`, surface `401`/`403` `statusBanner` feedback, reset stale `principal` state, and await async refreshes across `web/static/index.html`, extract `runServer()` in `cmd/server/main.go` to raise `cmd/server` coverage above `80%`, and re-verify all 8 tabs plus restricted `viewer` PAT and scoped `gat_svc_...` Service Account `403` flows via MCP Playwright.
- **Changes**:
  - Updated [`internal/api/auth_handlers.go`](../internal/api/auth_handlers.go), [`internal/api/auth_test.go`](../internal/api/auth_test.go), [`internal/api/web_console_test.go`](../internal/api/web_console_test.go), [`web/static/index.html`](../web/static/index.html), [`cmd/server/main.go`](../cmd/server/main.go), [`cmd/server/main_test.go`](../cmd/server/main_test.go), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - Interactive MCP Playwright E2E verification passed across all 8 tabs plus restricted `viewer` PAT (`403 Forbidden`), scoped `gat_svc_...` Service Account (`200 OK` on `host-check`, `403 Forbidden` on `ubuntu-os-release`), invalid token principal reset (`null`), and RBAC deletion/revocation/rotation workflows (`18` hash-chained audit events verified); `go test -count=1 -cover ./...` passing with `>= 82.4%` coverage across all 9 packages (`docs` 100.0%, `internal/database` 96.2%, `internal/audit` 95.5%, `internal/auth` 94.3%, `internal/mcp` 94.2%, `internal/plugins` 93.0%, `internal/api` 89.2%, `internal/core` 88.2%, `cmd/server` 82.4%).

### `ACT-015` — Verify Web Administration Console via MCP Playwright Across All 8 Tabs and Fix Declarative Plugin Banner
- **Timestamp (UTC)**: `2026-10-26T22:24:00Z`
- **GitHub Issue**: [#30](https://github.com/jmrenouard/api_executor/issues/30) (PR [#31](https://github.com/jmrenouard/api_executor/pull/31), commit `85a880f`)
- **Branch**: `test/issue-30-mcp-playwright-web-console`
- **Request**:
  - Verify the Web Administration Console (`web/static/index.html`) interactively across all 8 tabs using MCP Playwright against a live API Executor server instance, fix the declarative plugin status banner (`d.id`), eliminate browser console 404 errors on `/favicon.ico`, and expand `internal/api/web_console_test.go`.
- **Changes**:
  - Updated [`web/static/index.html`](../web/static/index.html), [`internal/api/web_console_test.go`](../internal/api/web_console_test.go), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - Interactive MCP Playwright E2E verification passed across all 8 tabs (`1. Command Executor`, `2. Ubuntu & RedHat Presets`, `3. RBAC Users & PATs`, `4. Service Accounts`, `5. Plugins & SQL Explorer`, `6. MCP Server & Traces`, `7. SHA-256 Audit & Logs`, `8. HTTPS/TLS & Files`) with `0` console errors; `go test -count=1 -cover ./...` passing (`docs` 100.0%, `internal/database` 96.2%, `internal/audit` 95.5%, `internal/auth` 94.3%, `internal/mcp` 94.2%, `internal/plugins` 93.0%, `internal/api` 88.4%, `internal/core` 88.2%, `cmd/server` 66.0%).

### `ACT-014` — Expand Unit and Integration Test Coverage Across Core Packages and REST API Endpoints
- **Timestamp (UTC)**: `2026-10-26T22:04:00Z`
- **GitHub Issue**: [#28](https://github.com/jmrenouard/api_executor/issues/28) (PR [#29](https://github.com/jmrenouard/api_executor/pull/29), commit `d97f19b`)
- **Branch**: `test/issue-28-unit-and-api-test-coverage`
- **Request**:
  - Expand unit and integration tests across `internal/core`, `internal/database`, `internal/audit`, `internal/auth`, `internal/plugins`, `internal/mcp`, `internal/api`, and `cmd/server` to achieve >= 85% statement coverage across all internal packages and cover all error/boundary paths.
- **Changes**:
  - Added [`internal/core/logger_test.go`](../internal/core/logger_test.go), [`internal/api/files_test.go`](../internal/api/files_test.go), and [`cmd/server/main_test.go`](../cmd/server/main_test.go).
  - Updated [`internal/core/logger.go`](../internal/core/logger.go), [`cmd/server/main.go`](../cmd/server/main.go), [`internal/database/db_test.go`](../internal/database/db_test.go), [`internal/audit/audit_test.go`](../internal/audit/audit_test.go), [`internal/auth/manager_test.go`](../internal/auth/manager_test.go), [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go), [`internal/mcp/server_test.go`](../internal/mcp/server_test.go), [`internal/api/audit_test.go`](../internal/api/audit_test.go), [`internal/api/auth_test.go`](../internal/api/auth_test.go), [`internal/api/mcp_test.go`](../internal/api/mcp_test.go), [`internal/api/plugin_test.go`](../internal/api/plugin_test.go), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - `go test -v -cover ./...` passing (`docs` 100.0%, `internal/database` 96.2%, `internal/audit` 95.5%, `internal/auth` 94.3%, `internal/mcp` 94.2%, `internal/plugins` 93.0%, `internal/api` 88.4%, `internal/core` 88.2%, `cmd/server` 66.0%).

### `ACT-013` — Align README cURL Examples, `sys-diagnostics` Action Aliases, Dockerfiles, and Governance Registers
- **Timestamp (UTC)**: `2026-10-26T20:09:00Z`
- **GitHub Issue**: [#26](https://github.com/jmrenouard/api_executor/issues/26)
- **Branch**: `fix/issue-26-readme-docker-and-governance-completeness`
- **Request**:
  - Fix `README.md` cURL preset example (`redhat-rpm-qa`), support hyphenated action aliases (`runtime-stats`, `network-interfaces`, `env-summary`) in `sys-diagnostics`, copy `plugins/` and configure `/app/certs` ownership for `appuser` in `Dockerfile`, `docker/Dockerfile.ubuntu`, and `docker/Dockerfile.redhat`, and restore full `Request`/`Changes`/`Result` and `Observed Symptom`/`Root Cause Analysis` fields across `docs/ACTION_LOGBOOK.md` and `docs/RCA_REGISTER.md`.
- **Changes**:
  - Updated [`internal/plugins/sys_diagnostics.go`](../internal/plugins/sys_diagnostics.go), [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go), [`README.md`](../README.md), [`Dockerfile`](../Dockerfile), [`docker/Dockerfile.ubuntu`](../docker/Dockerfile.ubuntu), [`docker/Dockerfile.redhat`](../docker/Dockerfile.redhat), [`docs/branding_test.go`](branding_test.go), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - `go test -v -cover ./...` passing (`docs` 100.0%, `internal/api` 77.3%, `internal/auth` 85.1%, `internal/audit` 79.1%, `internal/core` 72.5%, `internal/mcp` 65.9%, `internal/plugins` 67.2%).

### `ACT-012` — Fix OS Preset Catalog Rendering in Web Console and Add Declarative Plugin & System Log Panels
- **Timestamp (UTC)**: `2026-10-26T20:03:00Z`
- **GitHub Issue**: [#24](https://github.com/jmrenouard/api_executor/issues/24) (PR [#25](https://github.com/jmrenouard/api_executor/pull/25), commit `52bd633`)
- **Branch**: `fix/issue-24-web-console-presets-plugins-logs`
- **Request**:
  - Fix Tab 2 of `web/static/index.html` where `cat.tasks` was referenced instead of `cat.commands` (causing `0 tasks` to render), pass `cat.os_family` into `runPresetTask`, and add Web Console UI panels for dynamic declarative plugin registration (`POST /api/v1/plugins/declarative`), system application logs (`GET /api/v1/logs`), and action execution history (`GET /api/v1/history`).
- **Changes**:
  - Updated [`web/static/index.html`](../web/static/index.html) and [`internal/api/web_console_test.go`](../internal/api/web_console_test.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/api` 77.3%, `docs` 100.0%, `internal/auth` 85.1%, `internal/audit` 79.1%, `internal/core` 72.5%, `internal/mcp` 65.9%, `internal/plugins` 66.9%).

### `ACT-011` — Enforce RBAC and Service Account Authorization on PAT Issuance, MCP Tool Calls, TLS Renewal, and Preset Activation
- **Timestamp (UTC)**: `2026-10-26T19:50:00Z`
- **GitHub Issue**: [#22](https://github.com/jmrenouard/api_executor/issues/22) (PR [#23](https://github.com/jmrenouard/api_executor/pull/23), commit `51eab49`)
- **Branch**: `fix/issue-22-rbac-mcp-tls-preset-authorization`
- **Request**:
  - Remediate privilege escalation on `POST`/`DELETE /api/v1/auth/tokens`, enforce service-account `allowed_actions` and RBAC scopes on MCP `tools/call` (`execute_command`, `execute_plugin`, `db_query`, `db_list_tables`), and enforce authentication, authorization, and SHA-256 audit logging on `POST /api/v1/tls/renew` and `POST /api/v1/presets/activate`.
- **Changes**:
  - Updated [`internal/api/auth_handlers.go`](../internal/api/auth_handlers.go), [`internal/mcp/server.go`](../internal/mcp/server.go), [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/presets_handlers.go`](../internal/api/presets_handlers.go), [`internal/api/auth_test.go`](../internal/api/auth_test.go), [`internal/api/mcp_test.go`](../internal/api/mcp_test.go), [`internal/api/tls_test.go`](../internal/api/tls_test.go), and [`internal/api/presets_test.go`](../internal/api/presets_test.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/api` 77.2%, `internal/auth` 85.1%, `internal/audit` 79.1%, `internal/core` 72.5%, `internal/mcp` 65.9%, `internal/plugins` 66.9%).

### `ACT-010` — Add Custom SVG Logo, Panoramic Header Banner, and Comprehensive English README
- **Timestamp (UTC)**: `2026-10-26T19:29:00Z`
- **GitHub Issue**: [#11](https://github.com/jmrenouard/api_executor/issues/11) (PR [#21](https://github.com/jmrenouard/api_executor/pull/21), commit `573f337`)
- **Branch**: `docs/issue-11-svg-branding-and-english-readme`
- **Request**:
  - Create a custom vector SVG logo (`docs/assets/logo.svg`) and panoramic header banner (`docs/assets/header-banner.svg`) and rewrite `README.md` in English covering all v2.0 enterprise subsystems (HTTPS/TLS, Prometheus per-action telemetry, hierarchical timeouts, Ubuntu/RedHat Docker presets, Web Console, RBAC/PAT/Service Accounts, Declarative & SQL Plugins, MCP Server with trace retention, and SHA-256 hash-chained audit logging).
- **Changes**:
  - Added [`docs/assets/logo.svg`](assets/logo.svg), [`docs/assets/header-banner.svg`](assets/header-banner.svg), and [`docs/branding_test.go`](branding_test.go).
  - Updated [`README.md`](../README.md), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - `go test -v -cover ./...` passing (`docs` 100.0%, `internal/api` 76.8%, `internal/auth` 85.1%, `internal/audit` 79.1%, `internal/core` 72.5%, `internal/mcp` 68.3%, `internal/plugins` 66.9%).

### `ACT-009` — Build Pure Web Administration Console for Commands, Presets, Auth, Plugins, DB, MCP, Audit & TLS
- **Timestamp (UTC)**: `2026-10-26T19:23:00Z`
- **GitHub Issue**: [#10](https://github.com/jmrenouard/api_executor/issues/10) (PR [#20](https://github.com/jmrenouard/api_executor/pull/20), commit `e93e078`)
- **Branch**: `feat/issue-10-web-administration-console`
- **Request**:
  - Build a pure Web Administration Console (`web/static/index.html`) covering all 8 functional domains: Command Executor (with per-call timeout override and cURL snippet generator), Ubuntu & RedHat OS Task Presets, RBAC Users & Personal Access Tokens (`gat_pat_...`), Third-Party Service Accounts (`gat_svc_...`), Extensible Plugins & Read-Only SQL Explorer (`db-exposure`), Interactive MCP Server Playground & Trace Inspector (`mcp_tr_...`), SHA-256 Hash-Chained Audit Trail & Logs, and HTTPS/TLS Certificate Manager.
- **Changes**:
  - Updated [`web/static/index.html`](../web/static/index.html) and [`internal/api/router.go`](../internal/api/router.go).
  - Added [`internal/api/web_console_test.go`](../internal/api/web_console_test.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/api` 76.8%).

### `ACT-008` — Implement Model Context Protocol (MCP) Server with Persistent Trace Retention
- **Timestamp (UTC)**: `2026-10-26T06:34:00Z`
- **GitHub Issue**: [#9](https://github.com/jmrenouard/api_executor/issues/9) (PR [#19](https://github.com/jmrenouard/api_executor/pull/19), commit `4f84ba2`)
- **Branch**: `feat/issue-9-mcp-server-and-trace-retention`
- **Request**:
  - Implement a complete JSON-RPC 2.0 Model Context Protocol (`2024-11-05`) server (`internal/mcp`) exposing tools, resources, and prompts with full request/response trace retention (`mcp_tr_<hex>`) linked to the SHA-256 hash-chained audit trail.
- **Changes**:
  - Added [`internal/mcp/server.go`](../internal/mcp/server.go), [`internal/mcp/server_test.go`](../internal/mcp/server_test.go), [`internal/api/mcp_handlers.go`](../internal/api/mcp_handlers.go), and [`internal/api/mcp_test.go`](../internal/api/mcp_test.go).
  - Updated [`internal/core/config.go`](../internal/core/config.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/mcp` 68.3%, `internal/api` 76.8%).

### `ACT-007` — Add Extensible Plugin System with Declarative Modules and Read-Only Database Exposure
- **Timestamp (UTC)**: `2026-10-26T06:23:00Z`
- **GitHub Issue**: [#8](https://github.com/jmrenouard/api_executor/issues/8) (PR [#18](https://github.com/jmrenouard/api_executor/pull/18), commit `641bd54`)
- **Branch**: `feat/issue-8-extensible-plugins-and-db-exposure`
- **Request**:
  - Implement an extensible plugin system (`internal/plugins`) supporting both declarative YAML/JSON command modules with strict regex parameter sanitization and advanced native plugins (`db-exposure` for read-only database inspection/SELECT querying and `sys-diagnostics`).
- **Changes**:
  - Added [`internal/plugins/plugin.go`](../internal/plugins/plugin.go), [`internal/plugins/declarative.go`](../internal/plugins/declarative.go), [`internal/plugins/db_exposure.go`](../internal/plugins/db_exposure.go), [`internal/plugins/sys_diagnostics.go`](../internal/plugins/sys_diagnostics.go), [`internal/plugins/plugins_test.go`](../internal/plugins/plugins_test.go), [`plugins/network-audit.yaml`](../plugins/network-audit.yaml), [`internal/api/plugin_handlers.go`](../internal/api/plugin_handlers.go), and [`internal/api/plugin_test.go`](../internal/api/plugin_test.go).
  - Updated [`internal/core/config.go`](../internal/core/config.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/plugins` 66.9%, `internal/api` 76.8%).

### `ACT-006` — Implement RBAC User Management, Personal Access Tokens, and Third-Party Service Accounts
- **Timestamp (UTC)**: `2026-10-26T06:15:00Z`
- **GitHub Issue**: [#7](https://github.com/jmrenouard/api_executor/issues/7) (PR [#17](https://github.com/jmrenouard/api_executor/pull/17), commit `02535c7`)
- **Branch**: `feat/issue-7-rbac-users-tokens-and-service-accounts`
- **Request**:
  - Add RBAC user management (`admin`, `operator`, `viewer`), Personal Access Tokens (`gat_pat_...`) for remote calls, and Third-Party Service Accounts (`gat_svc_...`) with action-level scoping (`allowed_actions` exact & prefix wildcards) and key rotation.
- **Changes**:
  - Added [`internal/auth/manager.go`](../internal/auth/manager.go), [`internal/auth/manager_test.go`](../internal/auth/manager_test.go), [`internal/api/auth_handlers.go`](../internal/api/auth_handlers.go), and [`internal/api/auth_test.go`](../internal/api/auth_test.go).
  - Updated [`internal/core/config.go`](../internal/core/config.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/auth` 85.1%, `internal/api` 78.8%).

### `ACT-005` — Implement Tamper-Evident SHA-256 Hash-Chained Audit Trail and Structured Log Buffer
- **Timestamp (UTC)**: `2026-10-25T22:30:00Z`
- **GitHub Issue**: [#6](https://github.com/jmrenouard/api_executor/issues/6) (PR [#16](https://github.com/jmrenouard/api_executor/pull/16), commit `ab8e5ae`)
- **Branch**: `feat/issue-6-tamper-evident-audit-and-structured-logging`
- **Request**:
  - Implement a tamper-evident SHA-256 hash-chained audit trail (`internal/audit`) and a structured ring-buffer logger (`internal/core/logger.go`) with REST inspection endpoints (`/api/v1/audit/logs`, `/api/v1/audit/verify`, `/api/v1/logs`, `/api/v1/history`).
- **Changes**:
  - Added [`internal/audit/audit.go`](../internal/audit/audit.go), [`internal/audit/audit_test.go`](../internal/audit/audit_test.go), [`internal/api/audit_handlers.go`](../internal/api/audit_handlers.go), and [`internal/api/audit_test.go`](../internal/api/audit_test.go).
  - Updated [`internal/core/logger.go`](../internal/core/logger.go), [`internal/core/config.go`](../internal/core/config.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/router.go`](../internal/api/router.go), and [`cmd/server/main.go`](../cmd/server/main.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/audit` 79.1%, `internal/api` 83.2%, `internal/core` 75.5%).

### `ACT-004` — Add Security Architecture Analysis and Docker-Testable Ubuntu & RedHat OS Task Presets
- **Timestamp (UTC)**: `2026-10-25T22:27:00Z`
- **GitHub Issue**: [#5](https://github.com/jmrenouard/api_executor/issues/5) (PR [#15](https://github.com/jmrenouard/api_executor/pull/15), commit `ee302b2`)
- **Branch**: `feat/issue-5-security-analysis-and-os-presets-docker`
- **Request**:
  - Document the security architecture and threat model (`docs/SECURITY_AND_ARCHITECTURE_ANALYSIS.md`) and provide predefined, Docker-testable OS administration task catalogs for Ubuntu (`ubuntu`) and RedHat (`redhat`) via `GET /api/v1/presets` and `POST /api/v1/presets/activate`.
- **Changes**:
  - Added [`docs/SECURITY_AND_ARCHITECTURE_ANALYSIS.md`](SECURITY_AND_ARCHITECTURE_ANALYSIS.md), [`internal/core/os_presets.go`](../internal/core/os_presets.go), [`internal/core/os_presets_test.go`](../internal/core/os_presets_test.go), [`internal/api/presets_handlers.go`](../internal/api/presets_handlers.go), [`internal/api/presets_test.go`](../internal/api/presets_test.go), [`configs/ubuntu-tasks.yaml`](../configs/ubuntu-tasks.yaml), [`configs/redhat-tasks.yaml`](../configs/redhat-tasks.yaml), [`docker/Dockerfile.ubuntu`](../docker/Dockerfile.ubuntu), [`docker/Dockerfile.redhat`](../docker/Dockerfile.redhat), and [`docker-compose.os-test.yml`](../docker-compose.os-test.yml).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/core` 72.5%, `internal/api` 84.1%).

### `ACT-003` — Enable HTTPS/TLS by Default with Automatic X.509 Certificate Lifecycle Management
- **Timestamp (UTC)**: `2026-10-25T22:25:00Z`
- **GitHub Issue**: [#4](https://github.com/jmrenouard/api_executor/issues/4) (PR [#14](https://github.com/jmrenouard/api_executor/pull/14), commit `cfc9ef5`)
- **Branch**: `feat/issue-4-default-https-tls-certificate-manager`
- **Request**:
  - Enable HTTPS/TLS 1.2+ by default with automatic ECDSA P-256 self-signed X.509 certificate generation, hot rotation (`POST /api/v1/tls/renew`), PEM download (`GET /api/v1/tls/certificate`), and metadata inspection (`GET /api/v1/tls/info`).
- **Changes**:
  - Added [`internal/core/tls.go`](../internal/core/tls.go), [`internal/core/tls_test.go`](../internal/core/tls_test.go), and [`internal/api/tls_test.go`](../internal/api/tls_test.go).
  - Updated [`internal/core/config.go`](../internal/core/config.go), [`internal/api/handlers.go`](../internal/api/handlers.go), [`internal/api/router.go`](../internal/api/router.go), `internal/api/middleware.go`, and [`cmd/server/main.go`](../cmd/server/main.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/core` 72.5%, `internal/api` 84.0%).

### `ACT-002` — Add Per-Action Prometheus Metrics and Hierarchical Call Timeout System
- **Timestamp (UTC)**: `2026-10-25T22:23:00Z`
- **GitHub Issue**: [#3](https://github.com/jmrenouard/api_executor/issues/3) (PR [#13](https://github.com/jmrenouard/api_executor/pull/13), commit `9bd86b6`)
- **Branch**: `feat/issue-3-prometheus-action-metrics-and-timeouts`
- **Request**:
  - Enrich Prometheus telemetry with bounded per-action counters (`action_calls_total`, `action_calls_ok_total`, `action_calls_error_total`, `action_calls_failure_total`, `action_call_duration_seconds`) and implement a 4-tier hierarchical call timeout (`per-call > per-command > global default > 30s fallback`) with process-group termination.
- **Changes**:
  - Updated [`internal/core/config.go`](../internal/core/config.go), [`internal/core/executor.go`](../internal/core/executor.go), `internal/api/metrics.go`, [`internal/api/handlers.go`](../internal/api/handlers.go), and [`docs/docs.go`](docs.go).
  - Added [`internal/core/executor_test.go`](../internal/core/executor_test.go), `internal/core/process_unix.go`, `internal/core/process_windows.go`, and [`internal/api/metrics_timeout_test.go`](../internal/api/metrics_timeout_test.go).
- **Result**:
  - `go test -v -cover ./...` passing (`internal/core` 75.5%, `internal/api` 82.0%).

### `ACT-001` — Enforce English-Only Governance, Living Registers, and Strict Atomic Issue/PR/Merge Rules
- **Timestamp (UTC)**: `2026-10-25T22:20:00Z`
- **GitHub Issue**: [#2](https://github.com/jmrenouard/api_executor/issues/2) (PR [#12](https://github.com/jmrenouard/api_executor/pull/12), commit `64db254`)
- **Branch**: `docs/issue-2-atomic-governance-rules`
- **Request**:
  - Codify strict atomic GitHub workflow rules (`1 Item = 1 Issue = 1 Branch = 1 PR = 1 Merge`), mandatory English-only policy, and living governance registers (`docs/ACTION_LOGBOOK.md`, `docs/RCA_REGISTER.md`).
- **Changes**:
  - Added [`AGENTS.md`](../AGENTS.md), [`.agents/rules/atomic-workflow.md`](../.agents/rules/atomic-workflow.md), [`.agents/rules/english-only.md`](../.agents/rules/english-only.md), `.agents/rules/git-workflow.md`, `.agents/rules/github-workflow.md`, [`.agents/rules/project-governance.md`](../.agents/rules/project-governance.md), [`docs/ACTION_LOGBOOK.md`](ACTION_LOGBOOK.md), and [`docs/RCA_REGISTER.md`](RCA_REGISTER.md).
- **Result**:
  - Decomposed monolithic backlog into 10 atomic GitHub Issues (`#2`–`#11`) and verified `go test -v -cover ./...`.

