# Threat Model — Scorsese (STRIDE)

Living document. Severity/likelihood revisited each security-relevant phase. Passing tests does not equal "secure" — residual risks are tracked here.

## Assets
Customer PII (email), credentials (hashed), sessions, booking/payment records, admin capabilities, venue models, inventory integrity (no double-sell), audit trail.

## Trust zones
Browser (untrusted) → Next.js BFF (semi-trusted) → Go API (trusted) → DB/Redis/Storage/Payment (most privileged). Each inward hop re-validates.

## STRIDE

| Category | Threat | Mitigation |
|---|---|---|
| **Spoofing** | Credential stuffing / brute force | Argon2id, rate limiting, account lockout/throttling, MFA for admins (pre-prod) |
| | Session hijack | HttpOnly+Secure+SameSite cookies, server-side revocable sessions, short TTL + rotation |
| **Tampering** | Client-side price/seat manipulation | Server recomputes price & validates inventory; explicit DTOs; never trust client amounts |
| | SQL injection | Parameterized queries only; no string-concat SQL |
| | Webhook forgery | Signature verification + idempotency on payment webhooks |
| **Repudiation** | "I didn't do that admin action" | Append-only audit_logs with actor, ip, resource, metadata |
| **Information disclosure** | Secret leakage | No secrets in `NEXT_PUBLIC_`/bundles/logs/URLs; `.env` gitignored; log redaction; build-leak test |
| | Raw SQL/internal errors to client | Sanitized error envelope |
| | PII exposure | Minimize PII; ownership checks; encrypted connections |
| **Denial of service** | Request floods | Rate limits, request size limits, timeouts/context cancellation |
| | Lock contention on hot seats | Short hold TTL bounds lock duration; sweeper releases expired holds |
| **Elevation of privilege** | Customer → admin | Deny-by-default RBAC enforced server-side at API + service layers; frontend guard non-authoritative |
| | IDOR/BOLA | Ownership check on every object fetch; opaque UUIDs ≠ authorization |
| | Mass assignment | Explicit input DTOs; no binding straight to domain models |

## File-upload threats (venue models)
Signed + size-limited uploads; content-type + magic-byte validation; never execute uploaded content; served from isolated CDN origin.

## Residual risks / assumptions (to document as they arise)
- MFA for admins is **required before production**, not necessarily present in early phases.
- Real payment security depends on the chosen provider's hosted checkout (documented at integration time).
- `approximate` geometry can mislead if labels are ignored — mitigated by always surfacing the tier.
- Dev uses permissive CORS/`sslmode=disable` locally; production config tightens both (fail-secure validation).

## Verification matrix
Maps to [TESTING_STRATEGY](TESTING_STRATEGY.md) §Security: unauthenticated admin, customer→admin, direct admin API, BOLA, expired sessions, CSRF (where applicable), brute force, malicious input, SQLi, exposed env, build secret leakage, insecure uploads.
