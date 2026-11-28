# Security Architecture — Scorsese

Security is non-negotiable and designed in from Phase 0. We treat the system as if it will handle real customer PII and payments.

## 1. Principles
- **Deny-by-default** authorization everywhere.
- **Defense in depth** — no single control is the only control.
- **Server-side authority** — the browser is untrusted; all sensitive logic runs server-side.
- **Least privilege** — DB roles, tokens, and admin scopes are minimal.
- **Fail secure** — missing required prod secrets ⇒ startup fails, no insecure fallback.

## 2. AuthN / AuthZ
- **Passwords:** Argon2id (tuned memory/iters/parallelism via env). Never plaintext, never logged.
- **Sessions:** server-side session records; cookie is HttpOnly + SameSite=Lax/Strict + Secure (prod) + short TTL + rotation. Logout and privilege change **revoke** sessions.
- **RBAC:** roles → permissions join; checks at API layer via middleware + per-handler permission assertions. Three base roles: `customer`, `venue_admin`, `super_admin`.
- **Admin:** no public admin registration; admins provisioned by controlled CLI/seed-with-rotation process; **no hardcoded admin password or secret URL**. MFA required before production. Step-up auth for privileged ops.

## 3. Admin route protection (multi-layer)
1. Frontend route guard (UX only, never the security boundary).
2. Next.js server middleware validates session.
3. Go API middleware authenticates + authorizes every `/admin/*` call.
4. Service/repository layer re-checks scope for object-level access.

A customer **cannot** reach admin data/actions by editing a URL, manipulating client state, or calling the API directly — each layer independently verifies permissions.

## 4. Secret protection (mandatory)
Never expose API keys, DB credentials, tokens, payment/JWT/storage secrets in frontend code or browser traffic. Specifically never:
- put secrets in `NEXT_PUBLIC_*`, JS/TS bundles, localStorage, URLs, logs, or error responses;
- commit `.env`; expose DB connection strings or payment secret keys to clients.

Controls: `.env.example` (placeholders only), `.gitignore` protecting all secret files, **server-side config validation at startup**, secret **redaction in logging**, separate dev/prod configs, secrets excluded from Docker build contexts.

**Incident response if a secret leaks:** stop the operation → identify exposure → remove from code → **rotate the credential** → review git history + logs → document. Never assume deleting from the latest commit clears git history.

## 5. Database security
Parameterized queries only (no string-concatenated SQL); least-privilege runtime role separate from migrator; FK + constraints enforced; encrypted connections + restricted network in prod; raw SQL errors never returned to clients; PII protected and minimized; backups.

## 6. API security
AuthN, AuthZ, input validation, rate limiting, CORS allow-list, secure headers, request size limits, error sanitization, idempotency, audit logs, **mass-assignment** protection (explicit DTOs), **IDOR/BOLA** protection (ownership checks on every object fetch), **payment webhook signature verification**.

## 7. Payment security
Never store card details/CVV. Use provider hosted checkout / approved integration. Verify signature + payment status server-side; never trust frontend "success". Webhook idempotency + reconciliation. Dev uses a mock provider behind the same interface.

## 8. Verification (before completing relevant phases)
Test: unauthenticated admin access, customer→admin escalation, direct admin API calls, unauthorized object access (BOLA), expired sessions, invalid CSRF (where applicable), brute-force login, malicious input, SQLi attempts, exposed env vars, secret leakage in frontend builds, insecure file uploads. Automated security tests in CI (secret scanning, dependency CVE checks).

> Passing tests ≠ "secure." Remaining risks and deployment assumptions are documented in [THREAT_MODEL](THREAT_MODEL.md).

## 9. Venue model upload security
Signed, size-limited uploads to object storage via backend-issued URLs; validate GLB/glTF content-type + magic bytes; never execute uploaded content; serve from a separate CDN origin.

## 10. Reverse-engineering (REA) policy
REA is used **only** for authorized study of publicly observable behavior of reference apps. It must **never** bypass auth, access private APIs, extract credentials, circumvent payments, or copy proprietary assets. Reference UX (BookMyShow/District) is reproduced independently from public observation, not by using their private/unauthorized APIs.
