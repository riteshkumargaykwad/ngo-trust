-- Reverts 000001_init_schema.up.sql (children first). The pg_trgm extension is left installed.
DROP TABLE IF EXISTS email_outbox CASCADE;
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS transparency_scores CASCADE;
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP TABLE IF EXISTS evidence CASCADE;
DROP TABLE IF EXISTS expenses CASCADE;
DROP TABLE IF EXISTS allocations CASCADE;
DROP TABLE IF EXISTS milestones CASCADE;
DROP TABLE IF EXISTS donations CASCADE;
DROP TABLE IF EXISTS subscriptions CASCADE;
DROP TABLE IF EXISTS campaign_updates CASCADE;
DROP TABLE IF EXISTS donation_tiers CASCADE;
DROP TABLE IF EXISTS campaigns CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS ngo_documents CASCADE;
DROP TABLE IF EXISTS ngos CASCADE;
DROP TABLE IF EXISTS password_reset_tokens CASCADE;
DROP TABLE IF EXISTS refresh_tokens CASCADE;
DROP TABLE IF EXISTS users CASCADE;

DROP FUNCTION IF EXISTS trg_audit_immutable() CASCADE;
DROP FUNCTION IF EXISTS trg_expense_within_budget() CASCADE;
DROP FUNCTION IF EXISTS trg_milestone_transition() CASCADE;
DROP FUNCTION IF EXISTS trg_milestone_budget_within_target() CASCADE;
DROP FUNCTION IF EXISTS trg_campaign_requires_verified_ngo() CASCADE;
DROP FUNCTION IF EXISTS next_receipt_no();
DROP SEQUENCE IF EXISTS receipt_seq;
DROP FUNCTION IF EXISTS set_updated_at() CASCADE;
