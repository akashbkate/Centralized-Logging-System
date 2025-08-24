# Centralized Logging System (Golang + Docker)

Overview

This repo contains a simple centralized logging system implemented in Go
with Docker. It includes:

- Two client simulators (`client-auth`, `client-windows`) that generate logs and
  send them over UDP to the `log-collector`.
- `log-collector` receives logs, parses/enriches them, and forwards them to
  `log-server` via HTTP POST /ingest.
- `log-server` stores logs (file-based), provides `GET /logs` for queries and
  `/metrics` for basic stats.

Quick start

1. Build and run with Docker Compose:

```powershell
docker-compose up --build
```

2. Check logs API:

Get recent logs:

```powershell
curl http://localhost:8080/logs
```

Filter by username and blacklist:

```powershell
curl "http://localhost:8080/logs?username=baduser&is.blacklisted=true"
```

Metrics:

```powershell
curl http://localhost:8080/metrics
```

Project structure

Each service has its own folder with `main.go` and `Dockerfile`.

Next steps

- Add unit tests and CI.
- Improve parsing with more robust grammars.
- Swap file store for a database like MongoDB.
