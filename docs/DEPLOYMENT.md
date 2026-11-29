# Deployment — Scorsese

> Status: local development is **verified** (DB/Redis connect, migrations, seed,
> API + frontend served). Production images build; a real production target
> (managed DB, secret manager, real payments, admin MFA) is a documented,
> deliberate next step.

## Local development (verified)
```bash
cp .env.example .env            # fill local values (mock mode needs no real secrets)
docker compose up -d            # postgres+postgis, redis, minio
make migrate                    # apply DB migrations (migrator role)
make seed                       # demo cinema + stadium + events + inventory
make backend                    # run Go API (:8080)
cd web && npm install && npm run dev   # run Next.js (:3000)
```
Health: `GET /healthz` (live), `GET /readyz` (DB+Redis). CI must pass before merge.

## Production images (verified to build)
- **API:** `api/Dockerfile` — multi-stage Go build → distroless non-root; image ~21 MB, static binary, `EXPOSE 8080`.
  ```bash
  docker build -t scorsese-api ./api
  ```
- **Web:** `web/Dockerfile` — Node 22 multi-stage → `next start`; pass public config at build time only:
  ```bash
  docker build --build-arg NEXT_PUBLIC_API_BASE_URL=https://api.example.com -t scorsese-web ./web
  ```
Neither image contains secrets; runtime secrets are injected via environment at deploy time.

## Backup & retention
- **Postgres:** managed automated backups (daily full + PITR/WAL) in production; `pg_dump` for dev snapshots. Restore drills documented before go-live.
- **Object storage (venue models):** versioned bucket; models are regenerable from source.
- **Retention:** audit logs ~1y, recommendation logs ~90d (configurable; see DATABASE_DESIGN).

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

## Production readiness checklist (before go-live)
- [ ] Managed Postgres (+PostGIS), TLS, restricted network, automated backups + restore drill.
- [ ] Secret manager (not `.env`) for prod secrets; rotate JWT/payment/storage keys.
- [ ] Real payment provider wired server-side; webhook signature verification enabled.
- [ ] Admin **MFA** enforced; `APP_ENV=production` so config validation requires strong secrets and rejects wildcard CORS.
- [ ] CDN in front of object storage for GLB assets.
- [ ] OpenTelemetry exporter + error monitoring + alerts.
- [ ] Hosting target chosen (container host for Go API; container or Vercel-style host for the frontend).

Resolved during development: Go toolchain installed, Docker-based infra verified, images build, CI green, GitHub pushes working.
