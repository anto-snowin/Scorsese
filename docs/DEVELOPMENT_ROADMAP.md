# Development Roadmap — Scorsese

Phases run **in order**. Each phase: objectives → implementation → DB changes → tests → security review → docs → code review → acceptance → commit → push → remote verify → phase report (see [PROJECT_PROGRESS](PROJECT_PROGRESS.md) and §19 of the master plan).

| Phase | Title | Core acceptance |
|------:|-------|-----------------|
| 0 | Research & Architecture | Docs complete; plan reviewed; commit `docs: establish Scorsese architecture and roadmap` |
| 1 | Project Foundation | FE/BE start; PG+Redis connect; health checks pass; **no secrets committed**; CI green |
| 2 | Authentication & Security | Customers can't reach admin; unauth blocked; server-side authz; security tests pass |
| 3 | Venue & Event Management | Admin creates venue/sections/seats; events→venues; inventory via API |
| 4 | Cinema 3D Visualization | Explore cinema in 3D; seats selectable; selection matches backend metadata |
| 5 | Stadium 3D Visualization | Explore stadium; seat selection across tiers; acceptable perf |
| 6 | Seat View Simulation | Distinct per-seat camera; known obstructions detected; visibility tests pass; tier labeled |
| 7 | Ticketing & Booking | Double-booking prevented; holds expire correctly; confirmation reliable; idempotent payments |
| 8 | Seat Intelligence & Recommendations | Real metadata; deterministic/testable ranking; explanations trace to inputs |
| 9 | Complete UI & Integration | Full journey; responsive; loading/error states; consistent luxury design |
| 10 | QA & Production Readiness | All required tests pass; no known critical/high security issues; secrets safe; deploy docs verified; README accurate; all phase commits on remote |

## Phase detail (objectives summarized)

### Phase 0 — Research & Architecture ✅ (current)
Inspect repo, assess env, assess REA, produce all docs, design DB/API/security, define acceptance, present plan.
Deliverable: this documentation set. Commit: `docs: establish Scorsese architecture and roadmap`.
**Gate:** do not begin full implementation until architecture reviewed.

### Phase 1 — Project Foundation
Monorepo layout; Next.js + Go + PostgreSQL(+PostGIS) + Redis via Docker Compose; env validation (fail-secure); migration tooling; health endpoints (`/healthz`,`/readyz`); structured logging; GitHub Actions CI; initial luxury design system (tokens + base components).

### Phase 2 — Authentication & Security
Register/login/logout; server-side sessions; Argon2id; admin provisioning (no hardcoded creds); RBAC; protected admin routes + APIs; security middleware (rate-limit, headers, CORS, request-id, recovery); audit logging; security test suite.

### Phase 3 — Venue & Event Management
Venue/section/seat CRUD; geometry metadata + tiers; events + schedules; inventory setup; admin dashboard shell.

### Phase 4 — Cinema 3D Visualization
Blender cinema model → optimized GLB; R3F scene; camera controls; seat selection wired to DB coords; section highlight; seat metadata panel.

### Phase 5 — Stadium 3D Visualization
Simplified cricket stadium; tiers + sections; field geometry; per-seat selection; rendering optimization (instancing/LOD).

### Phase 6 — Seat View Simulation
First-person camera at eye-height + orientation; targets; raycasting; obstruction detection; visibility calc; deterministic seat scoring; accuracy indicators.

### Phase 7 — Ticketing & Booking
Availability; holds + TTL; PG row-level locking; booking lifecycle; mock payment provider behind abstraction; QR tickets; booking history; concurrency tests (no double-booking); idempotent callbacks.

### Phase 8 — Seat Intelligence & Recommendations
Scoring; Best View / Best Value; budget filter; comparison; personalized ranking; explanations.

### Phase 9 — Complete UI & Integration
Landing, discovery, event detail, venue explorer, seat preview, comparison, checkout, booking history, profile, admin dashboard; responsive; animations; accessibility.

### Phase 10 — QA & Production Readiness
Unit/integration/E2E/security/concurrency/3D-perf tests; DB optimization; error monitoring; logging; backup strategy; CI/CD verification; docs; deployment config.

## External prerequisites / blockers
- **GitHub auth** required to push each phase (currently unauthenticated).
- **Go toolchain** required from Phase 1 onward (currently not installed).
- **Blender** required for Phases 4–5 asset authoring (or use procedurally-generated/open-licensed placeholder GLBs).
- **REA** optional — only for authorized reference-app study; not required to build original code.

See [DECISION_LOG](DECISION_LOG.md) for rationale.
