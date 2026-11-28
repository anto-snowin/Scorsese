-- Migration 0003 — venues, geometry, events, inventory.
-- Coordinates use a shared right-handed, Y-up, metric frame (see
-- docs/3D_VISUALIZATION_ENGINE.md). DB coordinates == 3D scene coordinates.

-- ---------- Venues & models ----------
CREATE TABLE venues (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL,
    type          text NOT NULL CHECK (type IN ('cinema','cricket','football','sports','concert')),
    city          text NOT NULL DEFAULT '',
    timezone      text NOT NULL DEFAULT 'UTC',
    geometry_tier text NOT NULL DEFAULT 'approximate'
                       CHECK (geometry_tier IN ('approximate','calibrated','verified')),
    status        text NOT NULL DEFAULT 'draft'
                       CHECK (status IN ('draft','published','archived')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE venue_models (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id        uuid NOT NULL UNIQUE REFERENCES venues(id) ON DELETE CASCADE,
    coordinate_unit text NOT NULL DEFAULT 'meters',
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE venue_model_versions (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_model_id     uuid NOT NULL REFERENCES venue_models(id) ON DELETE CASCADE,
    version            int  NOT NULL,
    glb_object_key     text NOT NULL DEFAULT '',
    draco              boolean NOT NULL DEFAULT false,
    checksum           text NOT NULL DEFAULT '',
    calibration_status text NOT NULL DEFAULT 'approximate'
                            CHECK (calibration_status IN ('approximate','calibrated','verified')),
    is_current         boolean NOT NULL DEFAULT false,
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (venue_model_id, version)
);

-- ---------- Sections, seats, geometry ----------
CREATE TABLE sections (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id      uuid NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    name          text NOT NULL,
    tier          int  NOT NULL DEFAULT 0,
    kind          text NOT NULL DEFAULT 'seating' CHECK (kind IN ('seating','standing','field')),
    display_color text NOT NULL DEFAULT '#C9A24B',
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (venue_id, name)
);

CREATE TABLE seats (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    section_id  uuid NOT NULL REFERENCES sections(id) ON DELETE CASCADE,
    row_label   text NOT NULL,
    seat_number int  NOT NULL CHECK (seat_number > 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (section_id, row_label, seat_number)
);
CREATE INDEX idx_seats_section ON seats(section_id);

CREATE TABLE seat_geometry (
    seat_id       uuid PRIMARY KEY REFERENCES seats(id) ON DELETE CASCADE,
    x             double precision NOT NULL,
    y             double precision NOT NULL,
    z             double precision NOT NULL,
    yaw           double precision NOT NULL DEFAULT 0,   -- radians, rotation about Y
    pitch         double precision NOT NULL DEFAULT 0,   -- radians, look up/down
    eye_height    double precision NOT NULL DEFAULT 1.2, -- metres above seat base
    geometry_tier text NOT NULL DEFAULT 'approximate'
                       CHECK (geometry_tier IN ('approximate','calibrated','verified'))
);

-- Targets: the screen/stage/pitch a seat looks toward.
CREATE TABLE venue_targets (
    id       uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id uuid NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    kind     text NOT NULL CHECK (kind IN ('screen','stage','pitch','goal')),
    x        double precision NOT NULL,
    y        double precision NOT NULL,
    z        double precision NOT NULL,
    width    double precision NOT NULL DEFAULT 0,
    height   double precision NOT NULL DEFAULT 0
);

-- Obstacles stored as axis-aligned bounding boxes for deterministic ray tests.
CREATE TABLE venue_obstacles (
    id       uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id uuid NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    label    text NOT NULL DEFAULT '',
    min_x    double precision NOT NULL,
    min_y    double precision NOT NULL,
    min_z    double precision NOT NULL,
    max_x    double precision NOT NULL,
    max_y    double precision NOT NULL,
    max_z    double precision NOT NULL,
    opacity  double precision NOT NULL DEFAULT 1.0 CHECK (opacity BETWEEN 0 AND 1),
    CHECK (max_x >= min_x AND max_y >= min_y AND max_z >= min_z)
);

-- ---------- Events, schedules, inventory ----------
CREATE TABLE events (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id    uuid NOT NULL REFERENCES venues(id) ON DELETE RESTRICT,
    title       text NOT NULL,
    category    text NOT NULL CHECK (category IN ('movie','cricket','football','concert','sports')),
    description text NOT NULL DEFAULT '',
    poster_key  text NOT NULL DEFAULT '',
    status      text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','archived')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_events_venue ON events(venue_id);
CREATE INDEX idx_events_category ON events(category);

CREATE TABLE event_schedules (
    id        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id  uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    starts_at timestamptz NOT NULL,
    ends_at   timestamptz,
    status    text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled','cancelled','completed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, starts_at),
    CHECK (ends_at IS NULL OR ends_at > starts_at)
);
CREATE INDEX idx_schedules_event ON event_schedules(event_id);

-- Inventory: one row per (schedule, seat). Authoritative availability.
CREATE TABLE event_seats (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_schedule_id uuid NOT NULL REFERENCES event_schedules(id) ON DELETE CASCADE,
    seat_id           uuid NOT NULL REFERENCES seats(id) ON DELETE RESTRICT,
    price_cents       int  NOT NULL CHECK (price_cents >= 0),
    currency          text NOT NULL DEFAULT 'INR',
    status            text NOT NULL DEFAULT 'available'
                           CHECK (status IN ('available','held','booked','blocked')),
    version           int  NOT NULL DEFAULT 0,  -- optimistic lock (Phase 7)
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_schedule_id, seat_id)
);
CREATE INDEX idx_event_seats_schedule_status ON event_seats(event_schedule_id, status);

-- updated_at triggers
CREATE TRIGGER venues_updated_at BEFORE UPDATE ON venues
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER events_updated_at BEFORE UPDATE ON events
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
