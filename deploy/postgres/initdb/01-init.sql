-- Runs once (as the postgres superuser) when the dev container initializes.
-- Creates extensions (superuser-only) and the least-privilege app/migrator roles.
-- DEV ONLY credentials — production provisions roles via a secret manager.

-- Extensions needed across the schema.
CREATE EXTENSION IF NOT EXISTS pgcrypto;   -- gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS citext;     -- case-insensitive email
CREATE EXTENSION IF NOT EXISTS postgis;    -- spatial obstruction/geometry queries

-- Migrator role: owns DDL (runs migrations). Dev password only.
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'scorsese_migrator') THEN
    CREATE ROLE scorsese_migrator LOGIN PASSWORD 'scorsese_migrator_dev';
  END IF;
END$$;

-- Runtime app role: CRUD only, no DDL. Dev password only.
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'scorsese_app') THEN
    CREATE ROLE scorsese_app LOGIN PASSWORD 'scorsese_app_dev';
  END IF;
END$$;

-- Migrator may create objects in the public schema.
GRANT ALL ON SCHEMA public TO scorsese_migrator;

-- App role gets least privilege; default privileges ensure future tables
-- created by the migrator are usable by the app without further grants.
GRANT USAGE ON SCHEMA public TO scorsese_app;
ALTER DEFAULT PRIVILEGES FOR ROLE scorsese_migrator IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO scorsese_app;
ALTER DEFAULT PRIVILEGES FOR ROLE scorsese_migrator IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO scorsese_app;
