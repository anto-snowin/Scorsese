# Scorsese 🎬🏟️

> **See your seat before you book it.**

Scorsese is an independent, production-oriented **3D event ticketing and seat visualization platform**. Customers explore a venue in an interactive 3D environment, select an individual seat, preview the *simulated* viewing perspective from that seat, evaluate its quality with explainable scoring, compare alternatives, and book tickets.

Supported venue types: **cinemas, cricket stadiums, football stadiums, other sports venues, concert arenas**.

---

## Implementation Status

All 11 phases (0–10) are implemented and verified. See [`docs/PROJECT_PROGRESS.md`](docs/PROJECT_PROGRESS.md) for the per-phase record and commit hashes.

| Area | Status |
|------|--------|
| Architecture & design docs | ✅ |
| Backend (Go REST API) | ✅ build + unit + integration verified |
| Frontend (Next.js, luxury design) | ✅ build + unit verified |
| PostgreSQL + PostGIS + Redis | ✅ live-verified via Docker |
| Auth, RBAC, sessions, audit | ✅ verified (deny-by-default) |
| Venue/event/inventory management | ✅ verified |
| Cinema + stadium 3D visualization | ✅ (instanced rendering) |
| Seat view simulation + scoring | ✅ verified (obstruction detection) |
| Booking (no double-sell) + mock payments | ✅ concurrency-verified |
| Recommendations (Best View / Best Value) | ✅ deterministic, tested |
| Deployment (Docker images, CI) | ✅ |

> Honesty: simulated seat views are labeled by **geometry tier** (`approximate` / `calibrated` / `verified`) and are **never** presented as verified real-world photos. Seat scores are deterministic geometry calculations, not ML.

## Features

- **Discover** movies, matches, and concerts; filter by category.
- **Explore in 3D** — orbit/zoom/pan a cinema or a 2,500-seat stadium bowl; instanced seats (one draw call); 2D fallback when WebGL is unavailable.
- **Preview the view** from any seat (first-person camera at eye height looking at the screen/pitch) with a seat-quality score: visibility, distance, angle, elevation, and **ray-cast obstruction detection**.
- **Compare** up to 4 seats; see **Best View** / **Best Value** recommendations within a budget.
- **Book** — seat holds (row-level locking prevents double-booking) → mock payment → confirmed booking with a QR ticket → booking history.
- **Admin** — provisioned via a secure CLI (no hardcoded creds); dashboard for stats, venues, users; all admin APIs enforce RBAC server-side.

## Tech Stack

**Frontend:** Next.js 16 · React 19 · TypeScript · Tailwind v4 · React Three Fiber · Three.js · drei
**Backend:** Go 1.23+ · net/http · structured slog logging · Argon2id
**Data:** PostgreSQL 16 + PostGIS · Redis · versioned SQL migrations (golang-migrate)
**Infra:** Docker · docker-compose · MinIO (S3-compatible) · GitHub Actions CI

## Monorepo layout
```
web/                 Next.js frontend (App Router, luxury design system)
api/                 Go backend (cmd/{api,adminctl,seed} + internal/ modules)
db/migrations/       Versioned SQL migrations
deploy/postgres/     Dev DB init (extensions + least-privilege roles)
docker-compose.yml   postgres+postgis, redis, minio
docs/                Architecture, security, roadmap, ADRs, threat model
```

## Quick Start

Prerequisites: Node 22+, Go 1.23+, Docker Desktop (running), [golang-migrate](https://github.com/golang-migrate/migrate).

```bash
cp .env.example .env            # fill local values (mock mode needs no real secrets)

docker compose up -d            # postgres+postgis, redis, minio
make migrate                    # apply DB migrations (migrator role)
make seed                       # demo cinema + cricket stadium + events + inventory

# Backend  (http://localhost:8080)  — health: /healthz, /readyz
cd api && go run ./cmd/api

# Frontend (http://localhost:3000)
cd web && npm install && npm run dev
```

Provision an admin (password via env, never argv):
```bash
DATABASE_URL=... ADMIN_PASSWORD=... make admin EMAIL=you@example.com ROLE=super_admin
```

## Development commands
```bash
make up / down / logs           # infra
make migrate / migrate-down     # database
make backend / test             # Go API / Go tests (set TEST_DATABASE_URL for integration)
make web / web-build / web-lint # frontend
cd web && npm test              # frontend unit tests (Vitest)
```

## Testing
- **Go:** unit + repository/integration (Testcontainers-style against a real Postgres), including a **20-racer concurrency test** proving no double-booking, payment idempotency, and RBAC/BOLA.
- **Frontend:** Vitest unit tests; Playwright E2E smoke (`cd web && npm run e2e`).
- **CI** (GitHub Actions): lint, typecheck, build, unit + integration (with Postgres/Redis services), secret scanning (gitleaks), and `govulncheck`.

## Security
Argon2id hashing; HttpOnly/SameSite/Secure session cookies; deny-by-default RBAC enforced server-side on every admin route; rate limiting + account lockout; parameterized queries; mass-assignment & IDOR/BOLA protection; webhook signature verification; secret redaction in logs; fail-secure config validation. No secrets in `NEXT_PUBLIC_`, bundles, logs, or git. See [`docs/SECURITY_ARCHITECTURE.md`](docs/SECURITY_ARCHITECTURE.md) and [`docs/THREAT_MODEL.md`](docs/THREAT_MODEL.md).

## Deployment
Production Dockerfiles for both services (`api/Dockerfile` — distroless non-root; `web/Dockerfile` — Next standalone). See [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md). Production activation of a real payment provider, MFA for admins, and verified venue geometry are documented as separate, deliberate steps.

## Documentation
See [`docs/`](docs/): PROJECT_VISION, SYSTEM_ARCHITECTURE, DATABASE_DESIGN, API_SPECIFICATION, SECURITY_ARCHITECTURE, THREAT_MODEL, 3D_VISUALIZATION_ENGINE, DEVELOPMENT_ROADMAP, TESTING_STRATEGY, DEPLOYMENT, DECISION_LOG, PROJECT_PROGRESS.

## License
TBD.
