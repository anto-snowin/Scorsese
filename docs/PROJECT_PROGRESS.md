# Project Progress — Scorsese

Updated after every phase. Live source of truth for status.

**Last updated:** 2026-11-30 · **Current phase:** 10 (complete) 🎉

## Phase status
| Phase | Title | Status | Commit |
|------:|-------|--------|--------|
| 0 | Research & Architecture | 🟢 Complete (pushed) | `dd797d8` (rewritten author) |
| 1 | Project Foundation | 🟢 Complete (verified) | `99576c0` |
| 2 | Authentication & Security | 🟢 Complete (verified) | `4ebea00` |
| 3 | Venue & Event Management | 🟢 Complete (verified) | `f95febc` |
| 4 | Cinema 3D Visualization | 🟢 Complete (build-verified) | `d21da6d` |
| 5 | Stadium 3D Visualization | 🟢 Complete (verified) | `fe4d8a8` |
| 6 | Seat View Simulation | 🟢 Complete (verified) | `e556cff` |
| 7 | Ticketing & Booking | 🟢 Complete (verified) | `d32d70e` |
| 8 | Seat Intelligence & Recommendations | 🟢 Complete (verified) | `834e5d9` |
| 9 | Complete UI & Integration | 🟢 Complete (verified) | `7bb116d` |
| 10 | QA & Production Readiness | 🟢 Complete (verified) | (this commit) |

## Phase 10 — QA & Production Readiness (verified)
- **Tests:** Go unit + integration across 10 packages (incl. booking concurrency, RBAC/BOLA, idempotency, geometry/obstruction, recommendations); frontend Vitest; **Playwright E2E smoke (3 passing)**. CI runs all plus gitleaks + govulncheck.
- **Deployment:** production Dockerfiles — API distroless/non-root (**image built, ~21 MB**), web Node multi-stage; `.dockerignore` for both; E2E wired into CI.
- **Docs:** README rewritten to reflect the implemented app; DEPLOYMENT updated with verified commands, image builds, backup strategy, and a go-live checklist.
- **DB optimization:** indexes on hot paths (event_seats(schedule,status), sessions/holds expiry, audit, FKs); least-privilege runtime role.

### Phase 10 acceptance — verified
- [x] All required automated tests pass (Go 10/10 packages; frontend unit; E2E 3/3)
- [x] No known critical/high security issues unresolved (residual risks documented in THREAT_MODEL)
- [x] No secrets exposed (diff-verified; log redaction; only .env.example tracked)
- [x] Deployment instructions verified (local flow + API image build)
- [x] README reflects the actual application
- [x] All phase commits exist on remote `main`

## Definition of Done — status
Frontend ✅ · Go backend ✅ · Postgres+Redis ✅ · user auth ✅ · admin auth secure ✅ · admin APIs server-side authz ✅ · cinema 3D ✅ · stadium 3D ✅ · seat selection ✅ · first-person preview ✅ · visibility/obstruction ✅ · seat scores ✅ · comparison ✅ · recommendations ✅ · booking/inventory ✅ · double-booking prevented ✅ · payment simulation ✅ · admin venue mgmt ✅ · responsive luxury UI ✅ · automated tests pass ✅ · security checks done ✅ · docs accurate ✅ · all phase commits pushed ✅ · deployment instructions verified ✅.

Separately documented (not activated): real payment provider, admin MFA, verified real-world venue geometry, commercial ticket partnerships.

## Phase 9 — Complete UI & Integration (verified)
- **Shared auth-aware header** (sticky, backdrop blur) on every page: Events / Bookings / Admin / profile / sign-out, reflecting the session via `/me`.
- **New pages:** profile, admin dashboard (stats + venues + users tables, 401→login / 403→access-restricted), and in-explorer **seat comparison** (add up to 4 seats, compare overall/distance/price/obstruction).
- Landing refactored to use the global header; recommendations + comparison wired into the 3D explorer.
- Responsive (max-w containers, responsive grids, 16px mobile gutters); loading/error/empty states throughout; consistent luxury tokens.

### Phase 9 acceptance — verified
- [x] Complete user journey works (all routes serve; backend flows verified end-to-end across phases)
- [x] No broken navigation (live: /, /events, /login, /register, /profile, /bookings, /admin all → 200)
- [x] Responsive layout (grids collapse; mobile gutters)
- [x] Error/loading/empty states on every data view
- [x] Luxury design system consistent (shared header, tokens, Playfair + Inter)

## Phase 8 — Seat Intelligence & Recommendations (verified)
- **Backend `recommendations`:** composes the Phase 6 deterministic scorer with live schedule inventory (price + availability). Best View (rank by overall), Best Value (quality-per-rupee), budget filtering, and seat comparison. Only available seats recommended. Deterministic sort with seat_id tiebreaker; every result carries explanations that trace to the scoring inputs.
- **Frontend:** recommendations panel in the explorer (Best view / Best value toggle); clicking a recommendation selects that seat in the 3D view.
- **Tests:** 6 unit tests (best-view ordering, best-value ordering, budget filter, determinism, explanation traceability, compare order) via stubbed inventory + scorer.

### Phase 8 acceptance — verified
- [x] Recommendations use real seat metadata + inventory (live: cinema best-view 100/100, best-value front stalls)
- [x] Ranking deterministic + testable (unit tests; stable tiebreaker)
- [x] Explanations correspond to actual scoring inputs (test asserts score explanation flows through)

## Phase 7 — Ticketing & Booking (verified)
- **Schema (migration 0004):** seat_holds, bookings, booking_items, payments, refunds, tickets. Partial unique index = at most one active hold per seat.
- **Backend `bookings`:** hold (SELECT…FOR UPDATE row-lock + status gate), release, create booking from holds, pay via payment abstraction, booking history, ticket issuance. Background **sweeper** releases expired holds + stale pending bookings.
- **`payments`:** `Provider` interface + deterministic `MockProvider` (fail sentinel for declines) + HMAC webhook signature verification.
- **Idempotency:** booking idempotency_key + payment idempotency_key (UNIQUE); replays are no-ops.
- **Frontend:** "Book this seat" (hold→book→pay) with QR ticket display + login redirect on 401; booking-history page.
- **Tests:** concurrency (20 racers → 1 wins), lifecycle, payment idempotency, decline, hold release; payments unit tests.

### Phase 7 acceptance — verified (unit + live HTTP)
- [x] Double booking prevented (test: 20 racers→1; live: user2→409; seat→booked)
- [x] Failed/expired holds handled (release→available; sweeper; decline→not confirmed)
- [x] Booking confirmation reliable (hold→book→pay→confirmed + ticket)
- [x] Payment callbacks idempotent (re-pay same key→200, 1 payment, 1 ticket)
- [x] BOLA guarded (cross-user booking read→403) · unauth→401

## Phase 6 — Seat View Simulation (verified)
- **Backend `seatintelligence`:** deterministic geometry — eye-point from seat + eye_height, ray→target line of sight, **ray-AABB obstruction detection**, viewing-angle, distance, and elevation scoring with venue-type bands; weighted overall; full explanation; `algo_version` recorded. Public endpoint `GET /seats/{seatId}/view`.
- **Frontend:** first-person **"Preview the view from this seat"** (camera at eye-point looking at the target, drag to look around, exit button); live seat-quality panel (overall + visibility/distance/angle/elevation meters, obstruction warning), always-visible geometry-tier honesty label.
- **Tests:** 6 Go geometry tests (pillar blocks view, clear LOS, distance/angle ordering, determinism, ray-AABB).

### Phase 6 acceptance — verified
- [x] Selected seat produces a distinct camera perspective (first-person eye-point + lookAt target)
- [x] Known test obstructions are detected (live: rear-stalls seat behind pillar → obstructed, visibility 15; balcony correctly sees *over* the 5m pillar)
- [x] Visibility calculations pass geometric test cases (6 unit tests)
- [x] Approximate geometry clearly labelled (geometry_tier in API + UI banner)

## Phase 5 — Stadium 3D Visualization (verified)
- **Seed:** procedural cricket stadium "Oval Cricket Ground" — tiered bowl, 8 compass×tier sections (4 lower + 4 upper), **2,520 seats** facing the centre, a pitch/field target; published cricket event + schedule + 2,520 priced inventory seats.
- **3D engine generalized** (`VenueCanvas` replaces the cinema-only canvas): renders a screen plane (cinema) or a green field with pitch strip (stadium) from the venue target; **auto-fitting camera** from seat bounds (20m cinema → ~180m stadium bowl).
- **Performance:** seats render as a single raw `THREE.InstancedMesh` (one draw call, static matrices, per-instance colors) with `instanceId` picking.

### Phase 5 acceptance — verified
- [x] Users can explore the stadium (8 sections, 2,520 seats, pitch target; field rendered)
- [x] Seat selection works across tiers (2 tiers, seat Y 2–16m, instanced picking)
- [x] Scene performs acceptably (2,520 seats = 1 draw call via InstancedMesh)

## Phase 4 — Cinema 3D Visualization (build-verified)
- **Approach (ADR-0009):** procedural R3F geometry generated from DB seat coordinates — no Blender dependency; scene positions provably equal backend metadata.
- **3D engine:** React Three Fiber + drei. `CinemaCanvas` renders floor, emissive screen (from venue target), obstruction boxes, and **instanced seats** (`<Instances>` = one draw call) colored by section/availability/selection. OrbitControls (rotate/zoom/pan). Click a seat → selection; hover highlight; section hover-highlight.
- **Viewer:** `VenueViewer` lazy-loads the canvas (`dynamic`, `ssr:false`), shows a seat metadata panel (section/row/seat/price/status/position) and a **2D fallback** when WebGL is unavailable. Geometry-tier label always shown ("not a verified real-world view").
- **Data flow:** explore page merges venue seatmap (geometry) + schedule inventory (price/status) by seat_id. Event detail → "Explore seats in 3D".
- **Tests:** Vitest unit tests for the merge (seat coords preserved exactly, section + inventory resolved). CI runs `npm test`.

### Phase 4 acceptance
- [x] Users can explore the cinema in 3D (rotate/zoom/pan, instanced seats) — build-verified
- [x] Individual seats are selectable (click → panel) — build-verified
- [x] Selected seats match backend metadata (panel shows the exact API seat object at its DB coordinates; merge unit-tested)
- Note: interactive runtime confirmed via build + data pipeline + unit tests; a Playwright visual pass lands in Phase 10.

## Phase 3 — Venue & Event Management (verified)
- **Schema (migration 0003):** venues, venue_models, venue_model_versions, sections, seats, seat_geometry, venue_targets, venue_obstacles, events, event_schedules, event_seats — shared metric coordinate frame.
- **Backend modules:** `venues` (venues/sections/seats/geometry/targets/obstacles, seatmap) and `events` (events/schedules/inventory). Admin CRUD guarded per-permission; public reads for catalog + seatmap + schedule inventory.
- **Seed (`cmd/seed`):** procedurally generates "Aurora Grand Cinema" — 3 sections, 192 seats with real coordinates + yaw toward screen, a screen target, and a pillar obstruction fixture; plus a published event, schedule, and 192 priced inventory seats (3 tiers).
- **Frontend:** events discovery page (category filter).
- **Tests:** venues/events integration tests (seatmap round-trip, idempotent inventory generation).

### Phase 3 acceptance — ALL PASS ✅
- [x] Administrators can create a venue (live: POST /admin/venues = 201; no-auth = 401)
- [x] Administrators can create sections and seats (live: 201)
- [x] Events can be assigned to venues (live: 201)
- [x] Event inventory available through APIs (schedule seatmap = 192 priced seats, 3 tiers)

## Phase 2 — Authentication & Security (verified)
- **Schema (migration 0002):** users, roles, permissions, user_roles, role_permissions, sessions, audit_logs; seeded roles (customer/venue_admin/super_admin) + permissions.
- **Backend:** Argon2id password hashing (PHC format, constant-time verify); server-side revocable sessions (only token hash stored); HttpOnly/SameSite/Secure(prod) cookies; register/login/logout/me; RBAC middleware (deny-by-default); Redis-backed per-IP rate limiting; account lockout after 5 fails; append-only audit logging; sanitized error envelope; mass-assignment protection (DisallowUnknownFields).
- **Admin provisioning:** `cmd/adminctl` — password via env (not argv), no hardcoded creds, no public admin registration.
- **Protected admin endpoints:** /admin/stats, /admin/users, /admin/audit-logs (each RequireAuth + RequirePermission).
- **Frontend:** luxury login + register pages, typed API client (no secrets client-side).
- **CI:** backend job now runs Postgres+Redis services, applies migrations, runs unit+integration tests.

### Phase 2 acceptance — ALL PASS ✅
- [x] Customers cannot access admin operations (live: customer → /admin/stats = **403**)
- [x] Unauthenticated users cannot access protected endpoints (401 on /me and /admin/*)
- [x] Admin authorization enforced server-side (RequirePermission on every admin route)
- [x] Security tests pass (Go unit + integration; live E2E: register/login/RBAC/rate-limit/lockout)
- [x] Rate limiting verified (11th auth req/min/IP → **429**)
- [x] Cookie is HttpOnly + SameSite=Lax (Secure in prod)
| 3 | Venue & Event Management | ⬜ Not started | — |
| 4 | Cinema 3D Visualization | ⬜ Not started | — |
| 5 | Stadium 3D Visualization | ⬜ Not started | — |
| 6 | Seat View Simulation | ⬜ Not started | — |
| 7 | Ticketing & Booking | ⬜ Not started | — |
| 8 | Seat Intelligence & Recommendations | ⬜ Not started | — |
| 9 | Complete UI & Integration | ⬜ Not started | — |
| 10 | QA & Production Readiness | ⬜ Not started | — |

## Completed (Phase 0)
- Inspected local repo (empty git repo) and remote `anto-snowin/Scorsese` (empty, default branch `main`).
- Assessed environment: node 24, npm 11, docker 29, compose v5, python 3.12, git, gh 2.101.
- Assessed REA repository & install method; policy recorded (ADR-0008).
- Produced architecture/security/DB/API/3D/testing/roadmap docs + ADRs + threat model.
- Repo foundation: `.gitignore`, `.env.example`, `README.md`, branch aligned to `main`.

## Phase 1 — done so far
- Monorepo layout: `web/` (Next.js), `api/` (Go), `db/migrations/`, `deploy/`, `docker-compose.yml`.
- **Frontend:** Next 16 + React 19 + Tailwind v4; luxury design system (tokens, Playfair+Inter), landing page. **Build verified** (`npm run build` passes TS + build).
- **Backend:** Go API skeleton — config (fail-secure validation), structured logging w/ secret redaction, Postgres pool, Redis client, security middleware (request-id, recover, secure headers, CORS, access log), `/healthz` + `/readyz`, graceful shutdown.
- **DB:** Postgres+PostGIS compose service, init script (extensions + least-privilege `scorsese_app`/`scorsese_migrator` roles), migration 0001.
- **CI:** GitHub Actions (frontend lint/build, backend vet/build/test, gitleaks secret scan, govulncheck).

## Pending / blockers (needed to CLOSE Phase 1)
- 🟠 **Go toolchain not installed** → cannot `go mod tidy` / build / run the API / verify `/healthz`,`/readyz`. (User is installing Go.)
- 🟠 **Docker Desktop not running** → could not `docker compose up`, so DB/Redis connection + migration not runtime-verified.
- 🟢 **GitHub push** — working via cached git HTTPS credentials.
- 🟠 **Blender** — needed Phase 4–5.
- ⚪ **REA MCP** — deferred (ADR-0008).

## Phase 1 acceptance checklist — ALL PASS ✅
- [x] Frontend starts (build verified)
- [x] Backend starts (go run ./cmd/api, verified)
- [x] Database connects (app role, `/readyz` database:ok)
- [x] Redis connects (`/readyz` redis:ok)
- [x] Health checks pass (`/healthz` 200, `/readyz` 200)
- [x] No secrets committed (diff verified; logs show db/redis/jwt redacted)

**Bonus security verification:** `scorsese_app` role can SELECT but is DENIED
`CREATE TABLE` (least-privilege DDL separation confirmed live).

## Environment resolved
- Go 1.27.4 installed ✅ · Docker Desktop running ✅ · golang-migrate installed ✅
- MinIO image switched to quay.io (Docker Hub `latest` retired); not needed until Phase 3.

## Known bugs
- None observed (backend not yet runtime-tested).

## Test status
- Frontend build passes. No unit tests yet (added alongside features from Phase 2). Strategy in [TESTING_STRATEGY](TESTING_STRATEGY.md).

## Next actions
1. Commit + push Phase 1 scaffolding.
2. **User:** install Go 1.23+ and start Docker Desktop.
3. Then: `go mod tidy`, `docker compose up -d`, `make migrate`, run API, verify `/healthz` + `/readyz` → close Phase 1 acceptance.
4. Begin Phase 2 (Authentication & Security).
