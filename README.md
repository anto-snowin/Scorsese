# Scorsese 🎬🏟️

> **See your seat before you book it.**

Scorsese is an independent, production-oriented **3D event ticketing and seat visualization platform**. Customers explore a venue in an interactive 3D environment, select an individual seat, preview the *simulated* viewing perspective from that seat, evaluate its quality, compare alternatives, and book tickets.

Supported venue types: **cinemas / movie theatres, cricket stadiums, football stadiums, other sports venues, concert arenas**.

---

## ⚠️ Implementation Status

This repository is in **Phase 0 — Research & Architecture**. The code application is **not yet implemented**. What exists today is the engineering blueprint:

| Area | Status |
|------|--------|
| Architecture & design docs | ✅ In progress (Phase 0) |
| Backend (Go) | ⛔ Not started |
| Frontend (Next.js) | ⛔ Not started |
| Database (PostgreSQL/PostGIS) | ⛔ Not started |
| 3D engine | ⛔ Not started |

Nothing in this README describes a feature as working unless the table above says so. See [`docs/PROJECT_PROGRESS.md`](docs/PROJECT_PROGRESS.md) for live status.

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

## Quick Start (will be populated in Phase 1)

```bash
cp .env.example .env      # fill in local values
docker compose up -d      # postgres, redis, minio (planned)
# backend + frontend run commands added in Phase 1
```

## Security

Secrets are never committed, never placed in `NEXT_PUBLIC_` vars, and never sent to the browser. See [SECURITY_ARCHITECTURE](docs/SECURITY_ARCHITECTURE.md). Report vulnerabilities privately (process TBD in Phase 1).

## License

TBD.
