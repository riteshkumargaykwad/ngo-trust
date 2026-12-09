DROP INDEX IF EXISTS campaigns_active_end_date_idx;
DROP INDEX IF EXISTS campaigns_active_published_idx;
DROP INDEX IF EXISTS ngos_owner_uq;
ALTER TABLE users DROP COLUMN IF EXISTS last_failed_login_at;
