# Database Design — Scorsese

PostgreSQL 16 + PostGIS. UUID primary keys (`gen_random_uuid()`), `timestamptz` everywhere, FK + unique + check constraints enforced, versioned migrations. Runtime app role has CRUD only; a separate migrator role owns DDL.

## 1. ER Diagram

```mermaid
erDiagram
    users ||--o{ user_roles : has
    roles ||--o{ user_roles : grants
    roles ||--o{ role_permissions : includes
    permissions ||--o{ role_permissions : in
    users ||--o{ sessions : owns
    users ||--o{ bookings : places
    users ||--o{ favorites : saves
    users ||--o{ audit_logs : actor

    venues ||--o{ venue_models : has
    venue_models ||--o{ venue_model_versions : versioned
    venues ||--o{ sections : contains
    sections ||--o{ seats : contains
    seats ||--|| seat_geometry : located_by
    venues ||--o{ venue_obstacles : has
    venues ||--o{ venue_targets : has

    venues ||--o{ events : hosts
    events ||--o{ event_schedules : scheduled
    event_schedules ||--o{ event_seats : prices
    seats ||--o{ event_seats : instance_of

    event_seats ||--o{ seat_holds : held_as
    event_seats ||--o{ booking_items : booked_as
    bookings ||--o{ booking_items : contains
    bookings ||--o{ payments : paid_by
    payments ||--o{ refunds : refunded_by
    booking_items ||--|| tickets : issues

    seats ||--o{ seat_scores : scored
    seats ||--o{ seat_viewpoints : previews
    event_schedules ||--o{ recommendation_logs : logged
```

## 2. Tables (minimum set)

**Identity & access**
- `users` — id, email (unique, citext), password_hash (Argon2id), status, created_at, updated_at. No plaintext, no role column (roles via join).
- `roles` — id, name (unique: `customer`, `venue_admin`, `super_admin`), description.
- `permissions` — id, name (unique, e.g. `venue:create`, `booking:read:any`).
- `user_roles` — (user_id, role_id) PK, granted_at. `role_permissions` — (role_id, permission_id) PK.
- `sessions` — id, user_id, hashed_token, ip, user_agent, created_at, expires_at, revoked_at. Server-side session store so privileges can be revoked.

**Venue & geometry**
- `venues` — id, name, type (`cinema|cricket|football|sports|concert`), city, timezone, geometry_tier (`approximate|calibrated|verified`), status.
- `venue_models` — id, venue_id, current_version_id, coordinate_unit (`meters`).
- `venue_model_versions` — id, venue_model_id, version, glb_object_key, draco bool, checksum, calibration_status, created_by, created_at.
- `sections` — id, venue_id, name, tier, capacity, kind (`seating|standing|field`).
- `seats` — id, section_id, row_label, seat_number, UNIQUE(section_id,row_label,seat_number).
- `seat_geometry` — seat_id PK/FK, x,y,z (double, metres), yaw, pitch, eye_height, geometry_tier. 1:1 with seats.
- `venue_obstacles` — id, venue_id, label, shape (PostGIS geometry / AABB), height, opacity.
- `venue_targets` — id, venue_id, kind (`screen|stage|pitch|goal`), point (x,y,z), extent.

**Events & inventory**
- `events` — id, venue_id, title, category (`movie|cricket|football|concert|sports`), description, poster_key, status.
- `event_schedules` — id, event_id, starts_at, ends_at, status, UNIQUE(event_id,starts_at).
- `event_seats` — id, event_schedule_id, seat_id, price_cents, currency, status (`available|held|booked|blocked`), version (optimistic lock), UNIQUE(event_schedule_id,seat_id). **Inventory source of truth.**

**Booking & payment**
- `seat_holds` — id, event_seat_id, user_id, expires_at, status, idempotency_key. Enforced short TTL.
- `bookings` — id, user_id, status (`pending_payment|confirmed|cancelled|expired|refunded`), total_cents, currency, idempotency_key UNIQUE, created_at.
- `booking_items` — id, booking_id, event_seat_id UNIQUE, price_cents. (UNIQUE event_seat_id across active bookings prevents double-sell at the data layer.)
- `payments` — id, booking_id, provider, provider_ref, amount_cents, status, idempotency_key UNIQUE, raw_status, created_at.
- `refunds` — id, payment_id, amount_cents, status, reason, created_at.
- `tickets` — id, booking_item_id UNIQUE, qr_token (unique, signed), issued_at, checked_in_at.

**Intelligence & misc**
- `seat_scores` — id, seat_id, event_schedule_id?, visibility, angle, distance, elevation, obstruction, overall, algo_version, computed_at.
- `seat_viewpoints` — id, seat_id, target_id, has_obstruction, obstruction_label, line_of_sight bool, computed_at.
- `favorites` — (user_id, event_id) or (user_id, seat_id), created_at.
- `recommendation_logs` — id, user_id?, event_schedule_id, inputs jsonb, ranked_output jsonb, algo_version, created_at.
- `audit_logs` — id, actor_user_id, action, resource_type, resource_id, metadata jsonb, ip, created_at. Append-only.

## 3. Key integrity rules
- **Double-booking prevention (defense in depth):**
  1. `event_seats.status` transitioned under `SELECT ... FOR UPDATE`.
  2. `booking_items.event_seat_id` UNIQUE (partial unique on active bookings).
  3. Optimistic `version` column on `event_seats`.
- **Check constraints:** prices ≥ 0; `expires_at > created_at`; enum-like text via CHECK or native enums.
- **Foreign keys** enforced with sensible `ON DELETE` (RESTRICT for inventory, CASCADE for child geometry).
- **Indexes:** `event_seats(event_schedule_id,status)`, `seat_holds(expires_at)` (for sweeper), `sessions(expires_at)`, `audit_logs(created_at)`, PostGIS GIST on obstacle geometry, `users(email)`.

## 4. Migrations & retention
- Forward-only numbered SQL migrations (tool chosen Phase 1: `golang-migrate` candidate).
- Migrator role separate from runtime role.
- Retention: expired holds swept continuously; `recommendation_logs`/`audit_logs` retained per policy (default: audit 1y, rec logs 90d) — configurable, documented, not hardcoded.
- PII minimization: store only email + hashed password for customers initially.
