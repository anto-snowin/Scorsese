# System Architecture — Scorsese

## 1. Overview

Scorsese is a **three-tier system**: a Next.js frontend (public + user + admin), a modular Go REST backend, and a PostgreSQL/PostGIS + Redis data layer, with S3-compatible object storage for 3D venue models served via CDN. The browser **never** talks to the database, payment provider, or storage credentials directly — all privileged work is server-side.

```mermaid
flowchart TB
    subgraph Client["Browser (Desktop / Tablet / Mobile)"]
      UI["Next.js App Router<br/>React + Tailwind + shadcn/ui"]
      R3F["R3F / Three.js 3D Engine<br/>(lazy-loaded)"]
    end

    subgraph Edge["Edge / Hosting"]
      NEXT["Next.js Server<br/>(SSR, Route Handlers, Server Actions)"]
      CDN["CDN<br/>(GLB venue models, images)"]
    end

    subgraph Backend["Go API (REST, modular)"]
      MW["Middleware: authn/z, rate-limit,<br/>CORS, headers, request-id, validation"]
      SVC["Domain modules:<br/>auth, users, venues, geometry, events,<br/>inventory, seatintelligence, bookings,<br/>payments, recommendations, admin, audit"]
    end

    subgraph Data["Data Layer"]
      PG[("PostgreSQL + PostGIS<br/>authoritative inventory")]
      REDIS[("Redis<br/>cache, rate-limit, hold TTLs")]
      S3[("S3-compatible storage<br/>venue GLB models")]
    end

    PAY["Payment provider<br/>(mock in dev)"]

    UI -->|HTTPS JSON| NEXT
    R3F -->|GLB over HTTPS| CDN
    NEXT -->|server-side fetch<br/>session cookie / token| MW
    MW --> SVC
    SVC --> PG
    SVC --> REDIS
    SVC -->|signed URLs| S3
    CDN --> S3
    SVC -->|server-side only| PAY
    PAY -->|webhook + signature| MW
```

## 2. Why this shape
- **Go backend as the single authority** for inventory, money, and authorization. The frontend is a presentation + orchestration layer.
- **Next.js server layer** handles SSR, session cookies, and acts as a BFF proxy so secrets live on the server and the browser holds only an opaque session.
- **Separation of read vs. write paths**: discovery/browse reads are cacheable; booking writes are transactional and locked.

## 3. Frontend architecture
App Router with clear route groups:

```
app/
  (public)/            # landing, discovery, event detail, venue explorer, seat preview
  (auth)/              # login, register, profile, booking history, favorites
  (admin)/             # protected admin dashboard
  api/                 # Next route handlers (BFF proxy, webhooks relay if needed)
components/
  ui/                  # shadcn/ui primitives + design-system components
  three/               # 3D scene, controls, seat meshes (lazy-loaded)
  booking/             # seat map, hold timer, checkout
lib/
  api-client/          # typed fetch client (generated from OpenAPI)
  auth/                # session helpers (server-only)
  state/               # Zustand stores (client-only, minimal)
```

Rules: server components by default; `NEXT_PUBLIC_` only for non-secrets; 3D engine `dynamic()`-imported with a 2D fallback; loading/error/empty states everywhere; keyboard + a11y.

### Luxury design system (tokens)
Defined once as CSS variables / Tailwind theme tokens:
- **Surfaces:** charcoal `#15161A`, midnight `#0E0F13`, elevated card `#1C1E24`
- **Type:** ivory `#F3EEE4`, muted `#A8A398`
- **Accent:** champagne gold `#C9A24B`, bronze `#8C6A3A`
- **Typography:** elegant display serif (headings) + modern sans (body); fixed scale, line-heights, letter-spacing.
- **Motion:** Framer Motion, subtle (≤250ms) transitions, reduced-motion respected.

## 4. Backend architecture
Modular Go, clean separation (see [BACKEND modules](#) and §10 of the master plan):

```
cmd/api/              # entrypoint, wiring
internal/
  platform/           # config, logging, db, redis, http server, otel
  middleware/         # authn, authz, ratelimit, cors, headers, recovery
  auth/ users/ authorization/
  venues/ geometry/
  events/ inventory/
  seatintelligence/
  bookings/ payments/
  recommendations/ notifications/
  admin/ audit/
```

Each module: `handler` (HTTP) → `service` (business logic) → `repository` (interface) → `postgres` (impl). Domain models are plain structs; validation at the edge; errors centralized and sanitized.

## 5. 3D rendering architecture
See [3D_VISUALIZATION_ENGINE](3D_VISUALIZATION_ENGINE.md). Summary: Blender-authored venue → optimized GLB (Draco/Meshopt) in object storage → R3F scene with InstancedMesh seats, LOD, frustum culling → Raycaster for selection and line-of-sight/obstruction tests → first-person camera at seat eye-height.

## 6. Seat geometry & coordinate system
- Single **right-handed metric coordinate system** (metres), Y-up, shared by DB and 3D scene.
- Each seat stores position `(x,y,z)`, facing/orientation (yaw/pitch), and eye-height offset.
- Venue "targets" (screen centre, stage, pitch centroid) stored as points; obstructions stored as bounding geometry (PostGIS-backed where spatial queries help).
- The GLB model and DB coordinates must agree; a calibration step and a `geometry_tier` flag track trust. See [DATABASE_DESIGN](DATABASE_DESIGN.md).

## 7. Booking & payment architecture
- **PostgreSQL is authoritative.** Seat holds use row-level locking (`SELECT ... FOR UPDATE`) + short TTL; Redis assists with hold timers/caching but is never the source of truth.
- Booking lifecycle: `hold → pending_payment → confirmed | expired | cancelled | refunded`.
- Payments behind an interface with a **mock** dev provider; real provider verified server-side via webhook signatures; **idempotency keys** on booking + payment ops. See [API_SPECIFICATION](API_SPECIFICATION.md).

## 8. AuthN / AuthZ
Session-cookie auth (HttpOnly, SameSite, Secure in prod), Argon2id hashing, RBAC with deny-by-default. Admin APIs independently verify permissions server-side. See [SECURITY_ARCHITECTURE](SECURITY_ARCHITECTURE.md).

## 9. Recommendation engine
Deterministic, explainable scoring over seat geometry + inventory + price. "Best View" / "Best Value" / budget filtering, each explanation traceable to its scoring inputs. Optional offline Python for heavier analysis, but the serving path is deterministic Go.

## 10. Storage & infrastructure
Docker Compose (dev): postgres+postgis, redis, minio. GitHub Actions CI. OpenTelemetry traces/metrics. See [DEPLOYMENT](DEPLOYMENT.md).

## 11. Error handling
Backend returns a consistent error envelope `{ error: { code, message, details? } }`; raw SQL/internal errors never reach clients; everything logged with request-id and redacted secrets.

## 12. Scalability notes
- Stateless Go API → horizontal scale behind a load balancer.
- Read-heavy discovery cached in Redis + CDN.
- Booking contention isolated per event/seat rows; hold TTLs bound lock duration.
- 3D assets fully offloaded to CDN; frontend hosts statically where possible.

## 13. Security boundaries (trust zones)
```mermaid
flowchart LR
  B["Browser<br/>(untrusted)"] -->|public data + session| N["Next.js server<br/>(semi-trusted BFF)"]
  N -->|service token / forwarded session| A["Go API<br/>(trusted)"]
  A --> D["DB / Redis / Storage / Payment<br/>(most privileged)"]
```
Each inward boundary re-validates. Nothing trusts the client.
