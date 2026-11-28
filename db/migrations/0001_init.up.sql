-- Migration 0001 — foundation. Proves the migration pipeline end to end.
-- Real domain tables (users, venues, seats, bookings, ...) arrive in Phases 2–3
-- per docs/DATABASE_DESIGN.md.

CREATE TABLE IF NOT EXISTS service_info (
    key         text PRIMARY KEY,
    value       text NOT NULL,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

INSERT INTO service_info (key, value)
VALUES ('schema_phase', '1'),
       ('project', 'scorsese')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
