-- Migration 0002 — authentication, RBAC, sessions, audit.
-- See docs/SECURITY_ARCHITECTURE.md and docs/DATABASE_DESIGN.md.

-- ---------- Identity ----------
CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         citext NOT NULL UNIQUE,
    password_hash text   NOT NULL,                 -- Argon2id PHC string
    status        text   NOT NULL DEFAULT 'active'
                         CHECK (status IN ('active', 'disabled', 'locked')),
    failed_logins int    NOT NULL DEFAULT 0,
    locked_until  timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CHECK (position('@' in email) > 1)
);

-- ---------- RBAC ----------
CREATE TABLE roles (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL UNIQUE,
    description text NOT NULL DEFAULT ''
);

CREATE TABLE permissions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL UNIQUE,              -- e.g. 'venue:create'
    description text NOT NULL DEFAULT ''
);

CREATE TABLE user_roles (
    user_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id   uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id       uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- ---------- Sessions (server-side, revocable) ----------
-- Only a hash of the session token is stored; the raw token lives only in the
-- user's HttpOnly cookie.
CREATE TABLE sessions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  text NOT NULL UNIQUE,
    user_agent  text NOT NULL DEFAULT '',
    ip          inet,
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL,
    revoked_at  timestamptz,
    CHECK (expires_at > created_at)
);
CREATE INDEX idx_sessions_user ON sessions(user_id);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);

-- ---------- Audit (append-only) ----------
CREATE TABLE audit_logs (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    action        text NOT NULL,
    resource_type text NOT NULL DEFAULT '',
    resource_id   text NOT NULL DEFAULT '',
    metadata      jsonb NOT NULL DEFAULT '{}'::jsonb,
    ip            inet,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_created ON audit_logs(created_at);
CREATE INDEX idx_audit_actor ON audit_logs(actor_user_id);

-- updated_at trigger for users
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ---------- Seed roles & permissions ----------
INSERT INTO roles (name, description) VALUES
    ('customer',    'Standard customer: browse, book, manage own account'),
    ('venue_admin', 'Manages venues, events, inventory'),
    ('super_admin', 'Full administrative access');

INSERT INTO permissions (name, description) VALUES
    ('admin:read',            'Read admin dashboards and data'),
    ('venue:create',          'Create venues'),
    ('venue:update',          'Update venues'),
    ('venue:delete',          'Delete venues'),
    ('venue:model:upload',    'Upload venue 3D models'),
    ('venue:geometry:write',  'Edit venue geometry (sections/seats)'),
    ('venue:calibrate',       'Change calibration/geometry tier'),
    ('event:create',          'Create events'),
    ('event:update',          'Update events'),
    ('inventory:write',       'Manage ticket inventory and pricing'),
    ('booking:read:any',      'Read any user booking'),
    ('user:manage',           'Manage users and roles'),
    ('audit:read',            'Read audit logs');

-- super_admin gets every permission
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.name = 'super_admin';

-- venue_admin gets operational permissions (not user management / audit)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.name IN (
    'admin:read','venue:create','venue:update','venue:model:upload',
    'venue:geometry:write','venue:calibrate','event:create','event:update',
    'inventory:write','booking:read:any'
) WHERE r.name = 'venue_admin';

-- customer gets no admin permissions (deny by default).
