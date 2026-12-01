# API Executor (`go-admin-tool`)

**Zero-Trust Go remote command executor, 307-plugin operational ecosystem, container-safe Ubuntu & RedHat task presets, RBAC & Service Accounts, read-only SQLite explorer, async priority job queue with live SSE streaming, Human-in-the-Loop (HITL) + MicroLLM pre-execution gatekeeper, tamper-evident SHA-256 audit & MCP (`2024-11-05`) server, and 10-tab Web Administration Console.**

[![Docker Image Version](https://img.shields.io/docker/v/jmrenouard/api_executor?sort=semver&style=flat-square&logo=docker&logoColor=white)](https://hub.docker.com/r/jmrenouard/api_executor)
[![GitHub Release](https://img.shields.io/github/v/release/jmrenouard/api_executor?style=flat-square&logo=github)](https://github.com/jmrenouard/api_executor/releases/latest)
[![HTTPS/TLS 1.3 Default](https://img.shields.io/badge/Security-HTTPS%2FTLS_1.3_Default-10b981?style=flat-square)](https://github.com/jmrenouard/api_executor/blob/main/SECURITY.md)
[![MCP 2024-11-05](https://img.shields.io/badge/MCP-2024--11--05_JSON--RPC_2.0-a78bfa?style=flat-square)](https://api-executor.lightpath.fr/)
[![Docs Portal](https://img.shields.io/badge/Docs-MkDocs_Material_%7C_Di%C3%A1taxis-0ea5e9?style=flat-square)](https://api-executor.lightpath.fr/)
[![Cosign Signed](https://img.shields.io/badge/Supply_Chain-Sigstore_Cosign_OIDC-0ea5e9?style=flat-square)](https://github.com/jmrenouard/api_executor/blob/main/.github/workflows/docker-publish.yml)
[![License: GPL v3+](https://img.shields.io/badge/License-GPLv3%2B-blue?style=flat-square)](https://github.com/jmrenouard/api_executor/blob/main/LICENSE)

---

## Overview

**API Executor** (`go-admin-tool`) is a self-contained, zero-trust Go administration platform packaged on minimal **Alpine Linux 3.21** and running strictly as non-root **`appuser` (`10001:10001`)**. It exposes a hardened REST API, a JSON-RPC 2.0 **Model Context Protocol (MCP)** bastion for AI agents, Prometheus + OTLP observability, and a zero-build **10-tab Web Administration Console** inside a single static Go binary (`CGO_ENABLED=0`).

### Key Capabilities

- **HTTPS / TLS 1.3 Enabled by Default**: Auto-provisions an ECDSA P-256 certificate (`/app/certs/server.crt`, `server.key` with `0600` permissions) when none is mounted, supports mTLS client CA verification, HSTS headers, and zero-downtime rotation via `POST /api/v1/tls/renew`.
- **Guarded Command Execution & 4-Tier Timeouts**: Direct `exec.CommandContext` argv invocation with zero shell interpolation, process-group cleanup on timeout, `1 MiB` synchronous output ceiling, and deterministic timeout precedence (`per-call` > `per-command` > `executor.default_timeout` > `30s`).
- **307 Modular Plugins Across 10 Operational Domains**: `24` pure-Go native plugins, `1` built-in `ops-quick-tools` module, and `282` declarative YAML manifests spanning `SysAdmin`, `NetOps`, `SecOps`, `ContainerOps`, `Kubernetes`, `DataOps`, `DevOps`, `SRE`, `AIOps`, and `WebUtils` — plus guarded read-only SQLite exploration (`db-exposure`).
- **Zero-Trust MCP Bastion & Defense-in-Depth**:
  - **RBAC, PATs & Service Accounts**: `admin`, `operator`, `viewer`, and `service` roles, Personal Access Tokens (`gat_pat_*`), and wildcard-scoped Service Accounts (`gat_svc_*`) with `O(1)` SHA-256 constant-time verification.
  - **Human-in-the-Loop (`HITL`) Approvals**: Pre-execution gate (`POST /api/v1/approvals/{id}/approve|reject`) with canonical payload SHA-256 digests, distinct-approver separation, TOCTOU protection (`403`), and atomic single-use consumption (`409` on replay).
  - **Pluggable `MicroLLM` System-1 Gatekeeper (`microllm.guard.v1`)**: Loopback HTTP or UID `10001` CLI semantic guard with fail-closed `x_abstain` escalation to HITL.
  - **Read-Only `CISBenchmarks` Audit Preset (`cis.mcp.contract.v1`)**: Container-safe CIS compliance targets exposed via REST, declarative plugin actions, MCP resource `executor://cis-benchmarks/preset`, and prompt `cis-benchmark-audit`.
- **SHA-256 Hash-Chained Audit Trail & MCP Replay**: Tamper-evident cryptographic chains across audit logs (`GET /api/v1/audit/verify`) and MCP traces (`GET /api/v1/mcp/traces/verify`) with `dry_run` verification and `admin`-only `live` replay (`POST /api/v1/mcp/traces/{trace_id}/replay`).
- **Configurable Async Priority Job Queue & SSE Streaming**: Configurable `jobs:` worker pool (`High` / `Normal` / `Low` heap), `2 MiB` pooled ring log buffers, offset log polling (`/api/v1/jobs/{id}/logs`), and live Server-Sent Events (`/api/v1/jobs/{id}/stream`).
- **Probes, Prometheus & OTLP Export**: Public `/health`, `/healthz`, and `/readyz` probes, bounded-cardinality Prometheus `/metrics`, pull OTLP JSON (`/api/v1/metrics/otlp`), and outbound background `OTLPPusher` (`otlp_export.endpoint`).
- **10-Tab Web Administration Console**: Manage commands, Ubuntu/RedHat/CIS presets, RBAC users & PATs, Service Accounts, 307 plugins & SQL explorer, MCP playground & trace verify/replay, SHA-256 audit logs, TLS certificates, async jobs with SSE live logs, and HITL approvals.

---

## Supported Architectures & Image Tags

Official multi-architecture OCI manifest lists are built for **`linux/amd64`** and **`linux/arm64`**, run under **`USER 10001:10001`**, and are cryptographically signed with **Sigstore Cosign** keyless OIDC.

| Tag Pattern | Target | Notes |
| :--- | :--- | :--- |
| `v2.1.0` | `linux/amd64`, `linux/arm64` | Latest published immutable release tag (source `main` builds `v2.2.0`) |
| `v2.1`, `v2` | `linux/amd64`, `linux/arm64` | Semver minor and major floating release tags |
| `latest` | `linux/amd64`, `linux/arm64` | Latest stable non-prerelease image |
| `sha-<short>` | `linux/amd64`, `linux/arm64` | Immutable commit-pinned build tag |

---

## Quick Start

### Pull the Image

```bash
# Pull the latest published release image
docker pull jmrenouard/api_executor:v2.1.0

# Or pull the latest stable floating tag
docker pull jmrenouard/api_executor:latest
```

### Standalone Container (HTTPS Enabled by Default)

```bash
# Auto-provisions an ECDSA P-256 TLS certificate in /app/certs on first start
docker run -d \
  --name api-executor \
  -p 8080:8080 \
  jmrenouard/api_executor:v2.1.0
```

Open **`https://localhost:8080`** for the Web Administration Console, **`https://localhost:8080/swagger/index.html`** for OpenAPI docs, or **`https://localhost:8080/metrics`** for Prometheus telemetry.

### Production Deployment with Persistent Volumes

Ensure host directories are writable by **`10001:10001`** (`appuser:appgroup`) before starting the container:

```bash
mkdir -p certs data plugins secure_files
chown -R 10001:10001 certs data secure_files

docker run -d \
  --name api-executor \
  --restart unless-stopped \
  -p 8080:8080 \
  -u 10001:10001 \
  -e CONFIG_PATH=/app/config.yaml \
  -e TZ=UTC \
  -v "$(pwd)/config.yaml:/app/config.yaml:ro" \
  -v "$(pwd)/certs:/app/certs" \
  -v "$(pwd)/data:/app/data" \
  -v "$(pwd)/plugins:/app/plugins:ro" \
  -v "$(pwd)/secure_files:/var/log/secure_files" \
  --security-opt no-new-privileges:true \
  --cap-drop ALL \
  jmrenouard/api_executor:v2.1.0
```

### Production `docker-compose.yml`

```yaml
services:
  api-executor:
    image: jmrenouard/api_executor:v2.1.0
    container_name: api-executor
    restart: unless-stopped
    user: "10001:10001"
    userns_mode: "keep-id"
    ports:
      - "8080:8080"
    environment:
      - CONFIG_PATH=/app/config.yaml
      - TZ=UTC
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./certs:/app/certs
      - ./data:/app/data
      - ./plugins:/app/plugins:ro
      - ./secure_files:/var/log/secure_files
    security_opt:
      - no-new-privileges:true
    cap_drop:
      - ALL
    healthcheck:
      test: ["CMD", "wget", "--no-check-certificate", "-qO-", "https://127.0.0.1:8080/health"]
      interval: 30s
      timeout: 5s
      start_period: 5s
      retries: 3
```

---

## Healthchecks, Probes & Key API Endpoints

Verify container health and subsystem readiness directly over HTTPS:

```bash
docker inspect --format='{{json .State.Health.Status}}' api-executor
curl -k https://localhost:8080/health
curl -k https://localhost:8080/readyz
curl -k https://localhost:8080/api/v1/version
```

The server exposes `53` HTTP/REST routes across `49` static mux mounts:

| Endpoint | Method(s) | Purpose |
| :--- | :--- | :--- |
| `/` | `GET` | 10-tab pure-HTML/Alpine.js Web Administration Console |
| `/health`, `/healthz` | `GET` | Public liveness probe (`status`, `uptime_seconds`, `version`, `tls_enabled`) |
| `/readyz` | `GET` | Public readiness probe (`200` ready / `503` degraded across DB, TLS, jobs) |
| `/metrics` | `GET` | Bounded-cardinality Prometheus telemetry |
| `/api/v1/metrics/otlp` | `GET` | OpenTelemetry OTLP/HTTP JSON metrics snapshot |
| `/api/v1/version` | `GET` | Certified binary version, Git commit SHA, and config version probe |
| `/api/v1/config`, `/api/v1/configs/{profile}` | `GET` | Sanitized active configuration (`default`, `ubuntu`, `redhat`, `cis-benchmarks`) |
| `/api/v1/commands`, `/api/v1/execute` | `GET`, `POST` | Whitelisted command catalog and synchronous execution |
| `/api/v1/presets`, `/api/v1/presets/activate` | `GET`, `POST` | Container-safe Ubuntu, RedHat, and CIS audit presets |
| `/api/v1/jobs`, `/api/v1/jobs/{id}/stream` | `GET`, `POST` | Prioritized async jobs, chunked logs (`/logs`), and live SSE stream (`/stream`) |
| `/api/v1/plugins`, `/api/v1/plugins/execute` | `GET`, `POST` | 307-plugin catalog filtering (`?category=`, `?q=`, `?type=`) and execution |
| `/api/v1/db/tables`, `/api/v1/db/query` | `GET`, `POST` | Guarded read-only SQLite `SELECT` inspection |
| `/api/v1/mcp`, `/api/v1/mcp/traces/verify` | `GET`, `POST` | JSON-RPC 2.0 MCP server, SHA-256 trace chain verify, and replay (`/replay`) |
| `/api/v1/approvals`, `/api/v1/approvals/{id}/approve` | `GET`, `POST` | Single-use HITL approval queue, approval, and rejection |
| `/api/v1/audit/logs`, `/api/v1/audit/verify` | `GET` | Tamper-evident SHA-256 audit trail query and chain verification |
| `/api/v1/auth/login`, `/api/v1/auth/tokens`, `/api/v1/auth/service-accounts` | `GET`, `POST`, `DELETE` | RBAC users, Personal Access Tokens (`gat_pat_*`), and Service Accounts (`gat_svc_*`) |
| `/api/v1/tls/info`, `/api/v1/tls/certificate`, `/api/v1/tls/renew` | `GET`, `POST` | TLS metadata, PEM certificate download, and zero-downtime key rotation |
| `/swagger/index.html` | `GET` | Embedded OpenAPI / Swagger UI |

---

## Configuration & Container Volumes

| Container Path / Variable | Mode | Purpose |
| :--- | :--- | :--- |
| `CONFIG_PATH` (default `/app/config.yaml`) | Env | Path to primary YAML configuration (`server`, `auth`, `jobs`, `approval`, `gatekeeper`, `otlp_export`, `sandbox`, `multi_config`) |
| `TZ` (example `UTC`) | Env | Container timezone for audit timestamps and logs |
| `/app/config.yaml` | Read-only | Primary configuration file (supports `multi_config.profiles`: `default`, `ubuntu`, `redhat`, `cis-benchmarks`) |
| `/app/certs` | Read-write (`10001`) | Persistent TLS certificates (`server.crt`, `server.key`) |
| `/app/data` | Read-write (`10001`) | Persistent SQLite `history.db`, audit JSONL, and MCP trace storage |
| `/app/plugins` | Read-only | Custom and built-in declarative YAML plugin manifests |
| `/var/log/secure_files` | Read-only / RW | Chrooted directory served by `/api/v1/files` |

---

## Supply Chain Security & Cosign Verification

Published multi-architecture container images are signed keyless via GitHub Actions OIDC and recorded in the Sigstore Rekor transparency log. Verify image provenance before deployment:

```bash
cosign verify jmrenouard/api_executor:v2.1.0 \
  --certificate-identity-regexp "https://github.com/jmrenouard/api_executor/.*" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
```

Security controls enforced in the default container image:
- Non-root execution (`USER 10001:10001`) with `no-new-privileges:true` and `--cap-drop ALL`.
- Per-IP token-bucket rate limiting (`429`) and `1 MiB` request body caps (`413`).
- Fail-closed `auth.require_auth: true` option, `MicroLLM` System-1 gatekeeper, and distinct-admin HITL approvals.

---

## Documentation & Links

- **Live Documentation Portal (Diátaxis)**: [https://api-executor.lightpath.fr/](https://api-executor.lightpath.fr/)
- **Source Repository**: [https://github.com/jmrenouard/api_executor](https://github.com/jmrenouard/api_executor)
- **GitHub Releases & Checksums (`SHA256SUMS.txt`)**: [https://github.com/jmrenouard/api_executor/releases](https://github.com/jmrenouard/api_executor/releases)
- **Security Audit & Threat Model (`SECURITY.md`)**: [https://github.com/jmrenouard/api_executor/blob/main/SECURITY.md](https://github.com/jmrenouard/api_executor/blob/main/SECURITY.md)
- **Configuration Schema Reference**: [https://api-executor.lightpath.fr/03-reference/configuration/config-schema-and-profiles/](https://api-executor.lightpath.fr/03-reference/configuration/config-schema-and-profiles/)
- **REST & MCP API Reference**: [https://api-executor.lightpath.fr/03-reference/api-and-cli/rest-mcp-endpoints-and-env/](https://api-executor.lightpath.fr/03-reference/api-and-cli/rest-mcp-endpoints-and-env/)
- **License**: [GPL-3.0-or-later](https://github.com/jmrenouard/api_executor/blob/main/LICENSE)
