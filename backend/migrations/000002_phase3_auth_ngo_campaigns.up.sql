-- Phase 3: auth lockout window, one NGO per owner, faster campaign browsing.

-- Lockout rule (FR-1.6): 5 failed logins inside a 15 minute window lock the account.
-- The window needs to know when the last failure happened.
ALTER TABLE users ADD COLUMN last_failed_login_at timestamptz;

-- An NGO admin registers exactly one NGO (FR-2.1). The API maps a violation to HTTP 409.
CREATE UNIQUE INDEX ngos_owner_uq ON ngos (owner_user_id);

-- Public campaign list sorts newest first among active campaigns.
CREATE INDEX campaigns_active_published_idx ON campaigns (published_at DESC) WHERE status = 'active';
CREATE INDEX campaigns_active_end_date_idx  ON campaigns (end_date) WHERE status = 'active';
