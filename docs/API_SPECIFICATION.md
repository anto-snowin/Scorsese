# API Specification — Scorsese

REST over HTTPS, JSON. Base path `/api/v1`. Full OpenAPI 3.1 spec is generated in Phase 1+ (`openapi.yaml`); this doc defines the contract shape and key endpoints.

## Conventions
- **Auth:** session cookie (browser) → Next.js BFF → forwarded to Go API. Service-to-service uses a short-lived token. Protected endpoints return `401` (unauthenticated) / `403` (unauthorized).
- **Errors:** `{ "error": { "code": "snake_case", "message": "human readable", "details": {...}? } }`. Never leak SQL/internal detail.
- **IDs:** UUID. **Timestamps:** RFC3339 UTC. **Money:** integer `*_cents` + `currency`.
- **Idempotency:** mutating booking/payment calls accept `Idempotency-Key` header.
- **Pagination:** `?limit=&cursor=`; responses include `next_cursor`.
- **Validation:** all input validated server-side; mass-assignment blocked via explicit DTOs.

## Public / discovery
| Method | Path | Notes |
|---|---|---|
| GET | `/events` | filter by category, city, date; paginated |
| GET | `/events/{id}` | event detail + schedules |
| GET | `/events/{id}/schedules` | showings |
| GET | `/venues/{id}` | venue + geometry_tier + model version |
| GET | `/venues/{id}/model` | signed CDN URL for current GLB |
| GET | `/schedules/{id}/seatmap` | seats + availability + price (public, read) |
| GET | `/schedules/{id}/seats/{seatId}/view` | computed viewpoint metadata + geometry_tier |

## Auth & user
| Method | Path | Notes |
|---|---|---|
| POST | `/auth/register` | customer self-signup; rate-limited |
| POST | `/auth/login` | sets HttpOnly session cookie; rate-limited + lockout |
| POST | `/auth/logout` | revokes session |
| GET | `/me` | current user |
| GET | `/me/bookings` | own bookings (BOLA-guarded) |
| GET/POST/DELETE | `/me/favorites` | manage favorites |

## Seat intelligence
| Method | Path | Notes |
|---|---|---|
| GET | `/schedules/{id}/scores` | deterministic seat scores |
| GET | `/schedules/{id}/recommendations?mode=best_view\|best_value&budget=` | ranked + explanations |
| POST | `/schedules/{id}/compare` | body: seatIds[] → comparison table |

## Booking (transactional, idempotent)
| Method | Path | Notes |
|---|---|---|
| POST | `/schedules/{id}/holds` | create hold (row-lock); returns hold + expiry |
| DELETE | `/holds/{id}` | release hold |
| POST | `/bookings` | from valid holds → `pending_payment`; `Idempotency-Key` required |
| POST | `/bookings/{id}/pay` | initiate payment via provider abstraction (mock in dev) |
| GET | `/bookings/{id}` | own booking (BOLA-guarded) |
| GET | `/tickets/{id}` | QR ticket (signed token) |
| POST | `/payments/webhook` | provider → backend; **signature-verified**, idempotent |

## Admin (all deny-by-default, server-side RBAC)
Prefix `/admin`. Every endpoint independently verifies permission; frontend guard is cosmetic only.
| Method | Path | Permission |
|---|---|---|
| GET | `/admin/stats` | `admin:read` |
| CRUD | `/admin/venues` | `venue:*` |
| POST | `/admin/venues/{id}/models` | `venue:model:upload` (signed upload URL) |
| CRUD | `/admin/venues/{id}/sections` `/seats` | `venue:geometry:*` |
| PATCH | `/admin/seats/{id}/geometry` | `venue:geometry:write` |
| CRUD | `/admin/events` `/schedules` | `event:*` |
| PATCH | `/admin/schedules/{id}/inventory` `/pricing` | `inventory:write` |
| GET | `/admin/bookings` `/users` `/audit-logs` | `admin:read` + scoped |
| PATCH | `/admin/venues/{id}/calibration` | `venue:calibrate` |

## Health & ops
| Method | Path | Notes |
|---|---|---|
| GET | `/healthz` | liveness |
| GET | `/readyz` | DB + Redis readiness |
| GET | `/metrics` | OpenTelemetry/Prometheus (internal only) |

## Security headers (all responses)
`Content-Security-Policy`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Strict-Transport-Security` (prod), restrictive `CORS` (allow-list origins), request size limits, per-IP + per-account rate limits.
