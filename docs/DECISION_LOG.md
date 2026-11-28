# Decision Log (ADRs) — Scorsese

Lightweight architecture decision records. Newest first.

## ADR-0008 — REA installed on-demand, not required for greenfield build
**Status:** Accepted (Phase 0)
**Context:** The brief mandates configuring REA (Reverse Engineer Anything). REA is a reverse-engineering MCP for inspecting binaries/JS/Electron/.NET/websites. This project builds **original** code; the brief itself says to use normal source inspection for ordinary work and restricts REA to authorized study of publicly observable reference-app behavior.
**Decision:** Document REA's purpose, install method (`npx rea-agents setup` or the Claude plugin route), and policy now. Defer actual MCP registration until a concrete, authorized reverse-engineering need arises, because MCP registration modifies agent config and requires a session restart that cannot be completed in the current non-interactive session. Will **not** install both plugin and a separate MCP registration.
**Consequences:** No reverse-engineering capability active yet; none needed for Phases 0–3. Revisit if/when studying a reference app's observable UX.

## ADR-0009 — Procedural R3F geometry from DB coordinates (vs. Blender GLB)
**Status:** Accepted (Phase 4)
**Context:** The brief lists Blender/GLB authoring. Blender is not installed, and more importantly our seats are fully described by DB coordinates (x,y,z,yaw,eye_height) in a shared metric frame. A hand-authored GLB would duplicate that truth and risk drift.
**Decision:** Build the cinema/stadium geometry procedurally in React Three Fiber directly from the venue seatmap API (InstancedMesh for seats, generated screen/floor/obstacle meshes). The DB remains the single source of geometry truth; the GLB pipeline (venue_model_versions, object storage) stays in the schema for future imported/scanned models, labeled by geometry_tier.
**Consequences:** No Blender dependency; seat positions in the 3D scene provably match backend metadata (Phase 4 acceptance). Imported GLB support can be layered in later without schema change.

## ADR-0007 — Honest geometry tiers & deterministic scoring
**Status:** Accepted
**Decision:** Seat views labeled `approximate | calibrated | verified`; seat scores are deterministic geometry calculations with recorded `algo_version`, not ML. We never present simulated views as verified real-world photos, nor claim an ML model where none exists.

## ADR-0006 — PostgreSQL is the single source of truth for inventory
**Status:** Accepted
**Decision:** Booking inventory authority is Postgres with row-level locking (`FOR UPDATE`) + unique constraints + optimistic version. Redis assists (cache, hold timers) but is never authoritative. Idempotency keys on booking/payment.
**Rationale:** Correctness (no double-booking) over raw throughput.

## ADR-0005 — Payments behind an abstraction; mock in dev
**Status:** Accepted
**Decision:** A `PaymentProvider` interface with a mock implementation for development; real provider is a server-side-only swap with webhook signature verification + idempotency. No card/CVV storage.

## ADR-0004 — Session-cookie auth with server-side session store
**Status:** Accepted
**Decision:** HttpOnly/SameSite/Secure cookies backed by DB session records (revocable), Argon2id hashing, RBAC deny-by-default. Chosen over stateless-JWT-only so privilege changes revoke access immediately.

## ADR-0003 — Shared metric coordinate frame for DB and 3D
**Status:** Accepted
**Decision:** One right-handed, Y-up, metres coordinate system shared by DB seat geometry and GLB scene. No render-time fudge factors; mismatches are calibration bugs.

## ADR-0002 — Default branch `main`
**Status:** Accepted
**Decision:** Remote default is `main` (local was `master`); renamed local to `main` to match. No force pushes; each phase its own commit.

## ADR-0001 — Stack confirmed from brief after env check
**Status:** Accepted
**Context:** Env has node 24, npm 11, docker 29, python 3.12, git, gh. Go and Blender not yet installed; no local psql (Postgres via Docker).
**Decision:** Keep the prescribed stack (Next.js/React/TS/Tailwind/shadcn/R3F; Go REST; Postgres+PostGIS/Redis; Docker). Install Go (Phase 1) and Blender (Phase 4) when needed. Verify exact pinned versions + commit lockfiles before adding deps.
