# Scorsese 🎬🏟️

> **See your seat before you book it.**

Scorsese is an independent, production-oriented **3D event ticketing and seat visualization platform**. Customers explore a venue in an interactive 3D environment, select an individual seat, preview the *simulated* viewing perspective from that seat, evaluate its quality, compare alternatives, and book tickets.

Supported venue types: **cinemas / movie theatres, cricket stadiums, football stadiums, other sports venues, concert arenas**.

---

## ⚠️ Implementation Status

This repository is in **Phase 1 — Project Foundation**. Scaffolding is in place; most runtime verification is pending local tooling (Go install + Docker Desktop running).

| Area | Status |
|------|--------|
| Architecture & design docs | ✅ Complete (Phase 0) |
| Frontend (Next.js + luxury design system) | ✅ Scaffolded, **build verified** |
| Backend (Go API skeleton + health) | 🟡 Code complete, build/run **pending Go install** |
| Database (PostgreSQL/PostGIS) | 🟡 Compose + init + migration written, **pending Docker Desktop** |
| Redis | 🟡 Compose + client written, **pending Docker Desktop** |
| 3D engine | ⛔ Not started (Phase 4) |

Nothing in this README describes a feature as working unless the table above says so. See [`docs/PROJECT_PROGRESS.md`](docs/PROJECT_PROGRESS.md) for live status.

## Monorepo layout
```
web/                 Next.js frontend (App Router, Tailwind v4, luxury design system)
api/                 Go backend (cmd/api + internal/ modules)
db/migrations/       Versioned SQL migrations (golang-migrate format)
deploy/postgres/     Dev DB init (extensions + least-privilege roles)
docker-compose.yml   postgres+postgis, redis, minio
docs/                Architecture, security, roadmap, ADRs
```

---

## Tech Stack (planned)

**Frontend:** Next.js (App Router) · React · TypeScript · Tailwind CSS · shadcn/ui · Framer Motion · React Three Fiber · Three.js · Drei · Zustand
**Backend:** Go · REST · OpenAPI · structured logging
**Data:** PostgreSQL + PostGIS · Redis · versioned SQL migrations
**3D:** Blender (authoring) · glTF/GLB with Draco/Meshopt · InstancedMesh · LOD · Raycaster
**Intelligence:** deterministic geometry-based seat scoring (Go), optional Python for offline ML
**Infra:** Docker Compose · S3-compatible storage (MinIO in dev) · GitHub Actions · OpenTelemetry

## Documentation

| Doc | Purpose |
|-----|---------|
| [PROJECT_VISION](docs/PROJECT_VISION.md) | Product goals, scope, non-goals |
| [SYSTEM_ARCHITECTURE](docs/SYSTEM_ARCHITECTURE.md) | System, frontend, backend design + diagrams |
| [DATABASE_DESIGN](docs/DATABASE_DESIGN.md) | Schema, ER diagram, constraints |
| [API_SPECIFICATION](docs/API_SPECIFICATION.md) | REST contracts |
| [SECURITY_ARCHITECTURE](docs/SECURITY_ARCHITECTURE.md) | AuthN/Z, secrets, boundaries |
| [THREAT_MODEL](docs/THREAT_MODEL.md) | STRIDE threat analysis |
| [3D_VISUALIZATION_ENGINE](docs/3D_VISUALIZATION_ENGINE.md) | Rendering, geometry, visibility |
| [DEVELOPMENT_ROADMAP](docs/DEVELOPMENT_ROADMAP.md) | Phase-by-phase plan |
| [TESTING_STRATEGY](docs/TESTING_STRATEGY.md) | Test pyramid & standards |
| [DEPLOYMENT](docs/DEPLOYMENT.md) | Infra & deploy (planned) |
| [DECISION_LOG](docs/DECISION_LOG.md) | Architecture decision records |
| [PROJECT_PROGRESS](docs/PROJECT_PROGRESS.md) | Live phase/task tracker |

## Quick Start

Prerequisites: Node 22+, Go 1.23+, Docker Desktop (running), and [golang-migrate](https://github.com/golang-migrate/migrate) for DB migrations.

```bash
cp .env.example .env            # fill local values (mock mode needs no real secrets)

# 1. Infrastructure
docker compose up -d            # postgres+postgis, redis, minio

# 2. Database migrations (migrator role)
make migrate                    # or: migrate -path db/migrations -database "<MIGRATION_DATABASE_URL>" up

# 3. Backend API  (http://localhost:8080)
cd api && go mod tidy && go run ./cmd/api
#   health: GET /healthz (live) · GET /readyz (db+redis readiness)

# 4. Frontend  (http://localhost:3000)
cd web && npm install && npm run dev
```

## Security

Secrets are never committed, never placed in `NEXT_PUBLIC_` vars, and never sent to the browser. See [SECURITY_ARCHITECTURE](docs/SECURITY_ARCHITECTURE.md). Report vulnerabilities privately (process TBD in Phase 1).

## License

TBD.
