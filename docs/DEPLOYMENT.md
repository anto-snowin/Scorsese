# Deployment — Scorsese (planned)

> Status: **planned**. Concrete, verified deployment instructions are produced/validated in Phase 1 (local) and Phase 10 (production readiness). Nothing here is claimed as verified yet.

## Local development (target shape — Phase 1)
```bash
cp .env.example .env            # fill local values (no real secrets needed for mock mode)
docker compose up -d            # postgres+postgis, redis, minio
make migrate                    # apply DB migrations (migrator role)
make backend                    # run Go API (:8080)
npm --prefix web run dev        # run Next.js (:3000)
```
Health: `GET /healthz` (live), `GET /readyz` (DB+Redis). CI must pass before merge.

## Services (Docker Compose, dev)
- `postgres` (PostGIS image) — volume `pgdata/` (gitignored)
- `redis` — volume `redisdata/`
- `minio` — S3-compatible, volume `miniodata/`; bucket `scorsese-venue-models`
- `backend` (Go), `web` (Next.js) — added Phase 1

## Configuration & secrets
- Server-side env only; validated at startup (fail-secure if required prod secrets missing).
- `.env` never committed; secrets excluded from Docker build contexts.
- Only non-secret config uses `NEXT_PUBLIC_`.

## CI/CD (GitHub Actions — Phase 1)
Lint/typecheck → unit → integration (containers) → security scans (secret + CVE) → build. Push per completed phase; remote verified. No force pushes.

## Production (Phase 10 — to be designed & verified)
- Managed Postgres (+PostGIS) with restricted network, TLS, backups.
- Redis managed/clustered.
- Object storage + CDN for GLB assets.
- Stateless API behind load balancer; HTTPS everywhere; HSTS.
- OpenTelemetry → traces/metrics/alerts; error monitoring.
- Admin MFA enabled; real payment provider configured server-side.
- Separate prod config; secret manager (not `.env` files) for prod secrets.

## Open items / blockers
- GitHub push currently blocked (gh not authenticated).
- Go toolchain not installed locally yet.
- Hosting target (Vercel/other for FE; container host for Go) to be decided — see [DECISION_LOG](DECISION_LOG.md).
