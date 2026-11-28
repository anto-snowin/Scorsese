# Testing Strategy — Scorsese

We do not rely on "it looks like it works." Tests are written throughout, not bolted on. A failing test that reveals a defect is fixed at the source — never deleted, skipped, or weakened to go green.

## Test pyramid
```
        E2E (Playwright) — critical journeys
      Integration (API + DB + Redis, Testcontainers)
   Unit (Go services, TS components, geometry math)
```

## Go (backend)
- **Unit:** services, validation, scoring/geometry pure functions.
- **Repository:** against a real Postgres (Testcontainers), not mocks, for SQL correctness.
- **Handler:** request→response incl. authn/z, validation, error envelope.
- **Integration:** end-to-end API flows.
- **Concurrency:** N goroutines racing to book the same seat → exactly one succeeds (double-booking prevention). Hold expiry under contention.

## Frontend
- **Component:** shadcn/design-system components, states (loading/error/empty).
- **Form validation:** registration/login/checkout.
- **Auth:** route guards redirect; protected pages.
- **Playwright E2E:** discover → explore 3D → preview seat → hold → mock-pay → confirm → ticket.
- **Responsive checks:** desktop/laptop/tablet/mobile breakpoints.

## Database
- **Migration tests:** up/down apply cleanly.
- **Constraint tests:** unique/check/FK reject bad data.
- **Transaction tests:** booking atomicity.
- **Race-condition tests:** seat reservation under concurrency.

## 3D
- **Coordinate transform tests:** DB→scene mapping exact on fixtures.
- **Camera positioning tests:** seat eye-point + orientation deterministic.
- **Visibility tests:** clear line-of-sight passes; **seat-behind-pillar fixture MUST report obstruction**.
- **Obstruction tests:** known obstacles detected; false-positive guard.
- **Rendering performance tests:** FPS/draw-calls/memory budgets on a reference scene; instancing verified (seat count ≫ draw calls).

## Security
- **RBAC tests:** each permission enforced; deny-by-default.
- **IDOR/BOLA tests:** user A cannot read/modify user B's bookings/holds.
- **Admin access tests:** unauth + customer → admin endpoints rejected server-side.
- **AuthN tests:** session expiry, logout revocation, lockout/brute-force throttling.
- **Secret scanning:** CI gitleaks/trufflehog; fail build on leak.
- **Dependency CVEs:** `govulncheck`, `npm audit`/`osv-scanner` in CI.
- **Build leakage:** assert frontend bundle contains no secret env values.

## CI gates (GitHub Actions)
Format + lint + typecheck → unit → integration (containers) → security scans → build. A phase is not complete if required gates fail. Coverage tracked but correctness-of-critical-paths (booking, authz, geometry) prioritized over a raw % target.
