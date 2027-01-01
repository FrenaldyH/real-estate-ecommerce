-- Run once on a database created before this change.
-- AutoMigrate creates the new "_active" indexes, but it never drops the old ones,
-- and the old ones still block values that belong to deleted rows.
BEGIN;

DROP INDEX IF EXISTS idx_users_nik;
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_agents_user_id;
DROP INDEX IF EXISTS idx_agents_siup4;
DROP INDEX IF EXISTS idx_property_facility;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_nik_active         ON users (nik)       WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_active       ON users (email)     WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_agents_user_id_active    ON agents (user_id)  WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_agents_siup4_active      ON agents (siup4)    WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_property_facility_active ON property_facilities (property_id, facility_type_id) WHERE deleted_at IS NULL;

COMMIT;
