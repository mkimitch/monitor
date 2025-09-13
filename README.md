# Monitor: Active Service Checks + Realtime Dashboard (with Hardware Sensors)

This repository contains a Go-based monitoring daemon with a real‑time Svelte dashboard and a companion .NET hardware monitoring microservice (LibreHardwareMonitor). It runs active checks (Nagios-style) on a schedule, stores results in SQLite or PostgreSQL, serves a live web dashboard, exposes Prometheus metrics, and displays local system sensors (CPU/GPU temperature, load, memory, etc.).


## What it does

- Active health checks (pull-based) executed on a timer per service.
- Uses Nagios exit codes (0=OK, 1=WARNING, 2=CRITICAL, 3=UNKNOWN).
- Stores results in SQLite by default (optional PostgreSQL).
- Realtime web dashboard (Svelte):
  - Live updates via WebSocket for service states and stats.
  - Filtering, sorting, dependency map, trend graphs, sound alerts.
  - Hardware monitor panel fed by LibreHardwareMonitor via Server‑Sent Events (SSE).
- Prometheus exporter at `/metrics` for Grafana/Prometheus.


## Architecture overview

- `cmd/monitord/` — Entry point for the Go daemon (scheduler + HTTP servers).
- `pkg/config/` — YAML configuration + JSON Schema validation.
- `pkg/scheduler/` — Runs each configured check command on its own cadence.
- `pkg/storage/` — Storage interface with `sqlite` and `postgres` implementations.
- `pkg/server/` — Embedded HTTP server for the dashboard and API, plus reverse proxy to LHM:
  - API: `/api/services`, `/api/latest`, `/api/history`, `/api/stats`
  - WebSocket: `/ws` (message types: `initial_services`, `service_update`, `initial_stats`, `stats_update`)
  - Reverse proxy: `/lhm/*` → LibreHardwareMonitor (default `http://localhost:8888`)
  - Static UI: embedded from `pkg/server/static/`
- `pkg/exporter/` — Prometheus metrics at `:9090/metrics`.
- `dashboard/` — Svelte UI (build outputs to `pkg/server/static/`).
- `lhm-service/` — .NET 8 Web app wrapping LibreHardwareMonitor:
  - `/api/sensors` — JSON snapshot
  - `/api/stream` — SSE stream (1Hz) with the same shape as the snapshot
- `scripts/` — PowerShell checks (HTTP, ping, CPU, memory, disk, temps, etc.).

The monitoring model is ACTIVE (pull): a goroutine per service runs the configured command on a timer, recording state, duration, and output in the DB.


## Requirements

- Go >= 1.23 (see `go.mod`)
- Node.js (for dashboard build) — Vite + Svelte (Node 18+ recommended)
- .NET SDK 8.0 (for `lhm-service/` if running from source)
- Windows host (the provided checks are PowerShell and LHM targets Windows sensors)


## Getting started (Quick start)

1) Build the dashboard (once)

```powershell
cd dashboard
npm install
npm run build
```

This writes the production UI to `pkg/server/static/` for the Go server to embed and serve.

2) Start LibreHardwareMonitor service (sensors)

```powershell
cd lhm-service
# Option A: run in console
dotnet run
# Option B: install as a Windows service (optional)
# .\Install-Service.ps1  # requires admin
```

The LHM service listens on `http://localhost:8888`. The Go server proxies it at `/lhm/*` to avoid cross‑origin issues.

3) Start the Go daemon and dashboard

```powershell
# From repo root
$env:DASHBOARD_ADDR = "localhost:8090"   # optional (default)
$env:METRICS_ADDR   = "localhost:9090"   # optional (default)
# Optionally set LHM_URL if your LHM service is not on 8888
# $env:LHM_URL = "http://localhost:9000"

# Optional: choose storage backend (defaults to SQLite)
# $env:STORE = "postgres"; $env:DSN = "postgres://user:pass@host:5432/db?sslmode=disable"

# Run
go build ./cmd/monitord
./monitord.exe
```

4) Open the dashboard

- Dashboard: http://localhost:8090
- Sensors (proxied): http://localhost:8090/lhm/api/sensors
- Sensors stream (SSE): http://localhost:8090/lhm/api/stream
- Prometheus: http://localhost:9090/metrics


## Configuration

The scheduler is configured via `config.yaml` (validated with `pkg/config/schema.json`). Example entries included:

- HTTP check
- Ping check (parameter is `-target`)
- CPU / Memory / Disk usage
- System temperature (via `check_temp_lhm.ps1`)

Each service has:

- `name` — unique identifier for the service
- `command` — command and arguments (PowerShell scripts provided)
- `interval` — e.g. `"30s"`
- `timeout` — e.g. `"10s"`
- `retries` — number of retries before recording the final state

Nagios exit codes are expected from scripts:

- 0 = OK
- 1 = WARNING
- 2 = CRITICAL
- 3 = UNKNOWN

Outputs are recorded verbatim and can include performance data.


## Storage backends

- Default: SQLite (file `monitor.db` in repo root)
  - Pragma tuned for WAL mode
- PostgreSQL: set environment variables before starting `monitord`:

```powershell
$env:STORE = "postgres"
$env:DSN = "postgres://user:pass@host:5432/dbname?sslmode=disable"
```


## Dashboard features

- **Realtime updates (WebSocket)** — The server tracks changes and pushes diffs; components update independently.
- **Filtering / Sorting** — Search, group/status filters, and sort controls.
- **Trend graphs** — 24‑hour history per service.
- **Dependency map** — Visualize relationships between services.
- **Sound alerts** — Configurable audio + browser notifications (see `dashboard/src/stores/alerts.js`).
- **Hardware monitor** — CPU/GPU temperature, CPU load, memory usage.
  - Data source: LibreHardwareMonitor → proxied at `/lhm/*`.
  - Snapshot + realtime via SSE for smooth updates.


## API & endpoints

- Dashboard & static files: `/` (served from `pkg/server/static/`)
- WebSocket: `/ws`
- REST API:
  - `/api/services` — List of service names
  - `/api/latest` — Latest result per service
  - `/api/history?service=<name>&hours=24` — Recent results
  - `/api/stats` — Aggregated stats (last hour)
- Sensors (proxied):
  - `/lhm/api/sensors` — JSON snapshot
  - `/lhm/api/stream` — SSE stream (1Hz)
- Prometheus metrics: `:9090/metrics`


## Environment variables

- `CONFIG` — path to YAML config (default `config.yaml`)
- `SCHEMA` — path to JSON schema (default `pkg/config/schema.json`)
- `STORE` — `sqlite` (default) or `postgres`
- `DSN` — connection string (SQLite DSN or Postgres URL)
- `DASHBOARD_ADDR` — dashboard bind address (default `localhost:8090`)
- `METRICS_ADDR` — metrics bind address (default `localhost:9090`)
- `LHM_URL` — LibreHardwareMonitor origin for proxy (default `http://localhost:8888`)


## Development workflow

- Frontend (Svelte):

```powershell
cd dashboard
npm run dev
```

Use the dev server for rapid iteration. For the embedded UI served by Go, run `npm run build` and restart `monitord` to re‑embed assets.

- Backend (Go):

```powershell
go run ./cmd/monitord
```

- Sensors (.NET 8):

```powershell
cd lhm-service
dotnet run
```


## Directory layout (selected)

- `cmd/monitord/` — main.go (entrypoint)
- `pkg/config/` — YAML schema + loader
- `pkg/scheduler/` — active checks
- `pkg/storage/` — storage interface
  - `sqlite/` — SQLite implementation (default)
  - `postgres/` — Postgres implementation
- `pkg/server/` — HTTP server + WebSocket + reverse proxy + embedded static
- `pkg/exporter/` — Prometheus exporter
- `dashboard/` — Svelte app (outputs to `pkg/server/static/`)
- `lhm-service/` — .NET 8 LibreHardwareMonitor wrapper
- `scripts/` — PowerShell checks used by `config.yaml`


## Troubleshooting

- **Dashboard shows sensors disconnected**
  - Ensure the LHM service is running (console or installed service) on `http://localhost:8888`.
  - Check `http://localhost:8090/lhm/api/sensors` and `/lhm/api/stream` directly.
  - If LHM is on a different port/host, set `LHM_URL` before starting `monitord`.
  - Some AV products flag hardware access — allow `LhmService.exe` in Windows Security.
  - Some browser extensions/corporate proxies interfere with SSE — try a private window or disable blockers locally.

- **Frontend changes not visible**
  - Run `npm run build` in `dashboard/` and restart `monitord` so embedded assets are updated.
  - Hard refresh the browser (Ctrl+Shift+R).

- **Postgres connection issues**
  - Verify `STORE=postgres` and a valid `DSN`.
  - Example DSN: `postgres://user:pass@localhost:5432/monitor?sslmode=disable`.

- **Check scripts failing**
  - All scripts return Nagios codes; run them separately in PowerShell to see raw output and parameters.
  - `check_ping.ps1` uses `-target` (not `-host`).


## Notes & caveats

- The provided checks and hardware monitor target Windows. The Go daemon is cross‑platform but scripts would need adaptation for Linux/macOS.
- Temperature monitoring without LHM typically requires third‑party tooling on Windows; hence the included `lhm-service/` microservice.


## License

Add your license of choice here.
