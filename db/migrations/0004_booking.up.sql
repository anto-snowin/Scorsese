-- Migration 0004 — holds, bookings, payments, tickets.
-- PostgreSQL is the authoritative inventory. Double-booking is prevented by
-- row-level locking (SELECT ... FOR UPDATE) on event_seats plus status gating.

CREATE TABLE seat_holds (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_seat_id   uuid NOT NULL REFERENCES event_seats(id) ON DELETE CASCADE,
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status          text NOT NULL DEFAULT 'active'
                         CHECK (status IN ('active','released','expired','converted')),
    expires_at      timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at)
);
-- At most one ACTIVE hold per seat.
CREATE UNIQUE INDEX uniq_active_hold_per_seat
    ON seat_holds(event_seat_id) WHERE status = 'active';
CREATE INDEX idx_seat_holds_expiry ON seat_holds(expires_at) WHERE status = 'active';
CREATE INDEX idx_seat_holds_user ON seat_holds(user_id);

CREATE TABLE bookings (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status          text NOT NULL DEFAULT 'pending_payment'
                         CHECK (status IN ('pending_payment','confirmed','cancelled','expired','refunded')),
    total_cents     int  NOT NULL CHECK (total_cents >= 0),
    currency        text NOT NULL DEFAULT 'INR',
    idempotency_key text UNIQUE,
    created_at      timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz
);
CREATE INDEX idx_bookings_user ON bookings(user_id);

CREATE TABLE booking_items (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id    uuid NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    event_seat_id uuid NOT NULL REFERENCES event_seats(id) ON DELETE RESTRICT,
    price_cents   int  NOT NULL CHECK (price_cents >= 0),
    UNIQUE (booking_id, event_seat_id)
);
CREATE INDEX idx_booking_items_booking ON booking_items(booking_id);

CREATE TABLE payments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id      uuid NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    provider        text NOT NULL DEFAULT 'mock',
    provider_ref    text NOT NULL DEFAULT '',
    amount_cents    int  NOT NULL CHECK (amount_cents >= 0),
    currency        text NOT NULL DEFAULT 'INR',
    status          text NOT NULL DEFAULT 'pending'
                         CHECK (status IN ('pending','succeeded','failed','refunded')),
    idempotency_key text UNIQUE,
    raw_status      text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_payments_booking ON payments(booking_id);

CREATE TABLE refunds (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id  uuid NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    amount_cents int NOT NULL CHECK (amount_cents >= 0),
    status      text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','succeeded','failed')),
    reason      text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tickets (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_item_id uuid NOT NULL UNIQUE REFERENCES booking_items(id) ON DELETE CASCADE,
    qr_token        text NOT NULL UNIQUE,
    issued_at       timestamptz NOT NULL DEFAULT now(),
    checked_in_at   timestamptz
);
