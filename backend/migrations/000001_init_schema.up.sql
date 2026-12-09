-- Trust-NGO initial schema (Phase 2). PostgreSQL 15+.
-- Rules: UUID keys, NUMERIC money, CHECK constraints for status/amounts,
-- immutable audit log, budget and state-transition guards.
-- Error messages carry a TN_* tag so the Go service layer can map them to API errors.

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- ---------------------------------------------------------------- helpers
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE SEQUENCE receipt_seq START 1;

CREATE OR REPLACE FUNCTION next_receipt_no() RETURNS text AS $$
  SELECT 'TN-' || to_char(now() AT TIME ZONE 'UTC', 'YYYY') || '-' || lpad(nextval('receipt_seq')::text, 6, '0');
$$ LANGUAGE sql;

-- ---------------------------------------------------------------- M1 auth
CREATE TABLE users (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name               text        NOT NULL CHECK (length(btrim(name)) > 0),
  email              text        NOT NULL,
  phone              text,
  password_hash      text        NOT NULL,
  role               text        NOT NULL CHECK (role IN ('donor', 'ngo_admin', 'platform_admin')),
  is_active          boolean     NOT NULL DEFAULT true,
  failed_login_count integer     NOT NULL DEFAULT 0 CHECK (failed_login_count >= 0),
  locked_until       timestamptz,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_lower_uq ON users (lower(email));
CREATE TRIGGER users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE refresh_tokens (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  family_id   uuid        NOT NULL,                 -- all rotations of one login share a family (reuse detection)
  token_hash  text        NOT NULL UNIQUE,          -- SHA-256 of the token, never the token itself
  expires_at  timestamptz NOT NULL,
  revoked_at  timestamptz,
  replaced_by uuid REFERENCES refresh_tokens (id),
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx   ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);

CREATE TABLE password_reset_tokens (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash text        NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------- M2 NGO verification
CREATE TABLE ngos (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_user_id   uuid        NOT NULL REFERENCES users (id),
  name            text        NOT NULL CHECK (length(btrim(name)) > 0),
  registration_no text        NOT NULL UNIQUE,
  tax_80g_no      text,
  description     text,
  address         text,
  city            text,
  state           text,
  website         text,
  status          text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'verified', 'rejected', 'suspended')),
  review_note     text,
  reviewed_by     uuid REFERENCES users (id),
  reviewed_at     timestamptz,
  verified_at     timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ngos_reject_needs_reason CHECK (status <> 'rejected' OR length(btrim(coalesce(review_note, ''))) > 0)
);
CREATE INDEX ngos_owner_idx  ON ngos (owner_user_id);
CREATE INDEX ngos_status_idx ON ngos (status);
CREATE TRIGGER ngos_updated_at BEFORE UPDATE ON ngos FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE ngo_documents (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  ngo_id      uuid        NOT NULL REFERENCES ngos (id) ON DELETE CASCADE,
  doc_type    text        NOT NULL,
  file_name   text        NOT NULL,
  file_url    text        NOT NULL,
  sha256      char(64)    NOT NULL,
  mime        text        NOT NULL CHECK (mime IN ('application/pdf', 'image/jpeg', 'image/png')),
  size_bytes  bigint      NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 10485760),
  uploaded_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ngo_documents_ngo_idx ON ngo_documents (ngo_id);

-- ---------------------------------------------------------------- M3 campaigns
CREATE TABLE categories (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name       text        NOT NULL UNIQUE,
  slug       text        NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE campaigns (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  ngo_id        uuid          NOT NULL REFERENCES ngos (id),
  category_id   uuid          NOT NULL REFERENCES categories (id),
  title         text          NOT NULL CHECK (length(btrim(title)) > 0),
  description   text          NOT NULL DEFAULT '',
  cover_url     text,
  target_amount numeric(14,2) NOT NULL CHECK (target_amount > 0),
  raised_amount numeric(14,2) NOT NULL DEFAULT 0 CHECK (raised_amount >= 0),
  min_donation  numeric(14,2) NOT NULL DEFAULT 100 CHECK (min_donation > 0),
  start_date    date          NOT NULL DEFAULT current_date,
  end_date      date          NOT NULL,
  status        text          NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'completed', 'closed')),
  published_at  timestamptz,
  closed_at     timestamptz,
  created_at    timestamptz   NOT NULL DEFAULT now(),
  updated_at    timestamptz   NOT NULL DEFAULT now(),
  CONSTRAINT campaigns_dates_ok CHECK (end_date >= start_date)
);
CREATE INDEX campaigns_status_category_idx ON campaigns (status, category_id);
CREATE INDEX campaigns_ngo_idx             ON campaigns (ngo_id);
CREATE INDEX campaigns_end_date_idx        ON campaigns (end_date);
CREATE INDEX campaigns_title_trgm_idx      ON campaigns USING gin (title gin_trgm_ops);
CREATE TRIGGER campaigns_updated_at BEFORE UPDATE ON campaigns FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Only a verified NGO may create a campaign (FR-3.1).
CREATE OR REPLACE FUNCTION trg_campaign_requires_verified_ngo() RETURNS trigger AS $$
DECLARE s text;
BEGIN
  SELECT status INTO s FROM ngos WHERE id = NEW.ngo_id;
  IF s IS DISTINCT FROM 'verified' THEN
    RAISE EXCEPTION 'TN_NGO_NOT_VERIFIED: NGO % is not verified', NEW.ngo_id USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER campaigns_verified_ngo BEFORE INSERT ON campaigns
  FOR EACH ROW EXECUTE FUNCTION trg_campaign_requires_verified_ngo();

CREATE TABLE donation_tiers (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  campaign_id uuid          NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
  label       text          NOT NULL,
  amount      numeric(14,2) NOT NULL CHECK (amount > 0),
  impact_text text,
  sort_order  integer       NOT NULL DEFAULT 0
);
CREATE INDEX donation_tiers_campaign_idx ON donation_tiers (campaign_id);

CREATE TABLE campaign_updates (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  campaign_id uuid        NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
  author_id   uuid        NOT NULL REFERENCES users (id),
  title       text        NOT NULL,
  body        text        NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX campaign_updates_campaign_idx ON campaign_updates (campaign_id, created_at DESC);

-- ---------------------------------------------------------------- M4 donations
CREATE TABLE subscriptions (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  donor_id       uuid          NOT NULL REFERENCES users (id),
  campaign_id    uuid          NOT NULL REFERENCES campaigns (id),
  tier_id        uuid REFERENCES donation_tiers (id),
  amount         numeric(14,2) NOT NULL CHECK (amount > 0),
  frequency      text          NOT NULL DEFAULT 'monthly' CHECK (frequency IN ('monthly')),
  status         text          NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused', 'cancelled')),
  next_charge_at timestamptz   NOT NULL,
  created_at     timestamptz   NOT NULL DEFAULT now(),
  updated_at     timestamptz   NOT NULL DEFAULT now()
);
CREATE INDEX subscriptions_due_idx ON subscriptions (status, next_charge_at);
CREATE TRIGGER subscriptions_updated_at BEFORE UPDATE ON subscriptions FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE donations (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  donor_id           uuid          NOT NULL REFERENCES users (id),
  campaign_id        uuid          NOT NULL REFERENCES campaigns (id),
  tier_id            uuid REFERENCES donation_tiers (id),
  subscription_id    uuid REFERENCES subscriptions (id),
  amount             numeric(14,2) NOT NULL CHECK (amount > 0),
  currency           char(3)       NOT NULL DEFAULT 'INR',
  type               text          NOT NULL DEFAULT 'one_time' CHECK (type IN ('one_time', 'recurring')),
  is_anonymous       boolean       NOT NULL DEFAULT false,
  gateway            text          NOT NULL DEFAULT 'razorpay',
  gateway_order_id   text,
  gateway_payment_id text,
  status             text          NOT NULL DEFAULT 'initiated' CHECK (status IN ('initiated', 'success', 'failed', 'refunded')),
  receipt_no         text UNIQUE,
  failure_reason     text,
  paid_at            timestamptz,
  refunded_at        timestamptz,
  created_at         timestamptz   NOT NULL DEFAULT now(),
  CONSTRAINT donations_success_has_receipt CHECK (status NOT IN ('success', 'refunded') OR (receipt_no IS NOT NULL AND paid_at IS NOT NULL))
);
CREATE UNIQUE INDEX donations_gateway_payment_uq ON donations (gateway_payment_id) WHERE gateway_payment_id IS NOT NULL;
CREATE INDEX donations_donor_idx    ON donations (donor_id, created_at DESC);
CREATE INDEX donations_campaign_idx ON donations (campaign_id, status);

-- ---------------------------------------------------------------- M5 milestones
CREATE TABLE milestones (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  campaign_id     uuid          NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
  seq             integer       NOT NULL CHECK (seq > 0),
  title           text          NOT NULL,
  description     text          NOT NULL DEFAULT '',
  budget          numeric(14,2) NOT NULL CHECK (budget > 0),
  due_date        date,
  status          text          NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'in_progress', 'submitted', 'verified', 'rejected')),
  rejection_count integer       NOT NULL DEFAULT 0 CHECK (rejection_count >= 0),
  review_note     text,
  submitted_at    timestamptz,
  verified_by     uuid REFERENCES users (id),
  verified_at     timestamptz,
  created_at      timestamptz   NOT NULL DEFAULT now(),
  updated_at      timestamptz   NOT NULL DEFAULT now(),
  CONSTRAINT milestones_campaign_seq_uq UNIQUE (campaign_id, seq),
  CONSTRAINT milestones_reject_needs_reason CHECK (status <> 'rejected' OR length(btrim(coalesce(review_note, ''))) > 0)
);
CREATE TRIGGER milestones_updated_at BEFORE UPDATE ON milestones FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Sum of milestone budgets may not exceed the campaign target (FR-5.1).
CREATE OR REPLACE FUNCTION trg_milestone_budget_within_target() RETURNS trigger AS $$
DECLARE tgt numeric; total numeric;
BEGIN
  SELECT target_amount INTO tgt FROM campaigns WHERE id = NEW.campaign_id FOR UPDATE;
  SELECT coalesce(sum(budget), 0) INTO total FROM milestones
   WHERE campaign_id = NEW.campaign_id AND id <> NEW.id;
  IF total + NEW.budget > tgt THEN
    RAISE EXCEPTION 'TN_MILESTONE_BUDGET_EXCEEDS_TARGET: % + % > %', total, NEW.budget, tgt USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER milestones_budget_guard BEFORE INSERT OR UPDATE OF budget ON milestones
  FOR EACH ROW EXECUTE FUNCTION trg_milestone_budget_within_target();

-- Legal status transitions only (FR-5.2); see docs/uml/state-diagrams.md.
CREATE OR REPLACE FUNCTION trg_milestone_transition() RETURNS trigger AS $$
BEGIN
  IF NEW.status = OLD.status THEN
    RETURN NEW;
  END IF;
  IF (OLD.status, NEW.status) IN (
       ('planned', 'in_progress'),
       ('in_progress', 'submitted'),
       ('submitted', 'verified'),
       ('submitted', 'rejected'),
       ('rejected', 'in_progress')) THEN
    RETURN NEW;
  END IF;
  RAISE EXCEPTION 'TN_ILLEGAL_TRANSITION: milestone % -> %', OLD.status, NEW.status USING ERRCODE = 'check_violation';
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER milestones_transition_guard BEFORE UPDATE OF status ON milestones
  FOR EACH ROW EXECUTE FUNCTION trg_milestone_transition();

CREATE TABLE allocations (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  donation_id  uuid          NOT NULL REFERENCES donations (id),
  campaign_id  uuid          NOT NULL REFERENCES campaigns (id),
  milestone_id uuid REFERENCES milestones (id),     -- NULL = general campaign pool
  amount       numeric(14,2) NOT NULL CHECK (amount > 0),
  status       text          NOT NULL DEFAULT 'reserved' CHECK (status IN ('reserved', 'released', 'reversed')),
  released_at  timestamptz,
  created_at   timestamptz   NOT NULL DEFAULT now(),
  CONSTRAINT allocations_released_has_time CHECK (status <> 'released' OR released_at IS NOT NULL)
);
CREATE INDEX allocations_donation_idx  ON allocations (donation_id);
CREATE INDEX allocations_milestone_idx ON allocations (milestone_id);
CREATE INDEX allocations_campaign_idx  ON allocations (campaign_id);

CREATE TABLE expenses (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  milestone_id uuid          NOT NULL REFERENCES milestones (id) ON DELETE CASCADE,
  amount       numeric(14,2) NOT NULL CHECK (amount > 0),
  vendor       text          NOT NULL,
  category     text,
  spent_on     date          NOT NULL,
  description  text,
  created_by   uuid          NOT NULL REFERENCES users (id),
  created_at   timestamptz   NOT NULL DEFAULT now()
);
CREATE INDEX expenses_milestone_idx ON expenses (milestone_id);

-- Total expenses may not exceed the milestone budget (FR-5.3).
CREATE OR REPLACE FUNCTION trg_expense_within_budget() RETURNS trigger AS $$
DECLARE bud numeric; total numeric;
BEGIN
  SELECT budget INTO bud FROM milestones WHERE id = NEW.milestone_id FOR UPDATE;
  SELECT coalesce(sum(amount), 0) INTO total FROM expenses
   WHERE milestone_id = NEW.milestone_id AND id <> NEW.id;
  IF total + NEW.amount > bud THEN
    RAISE EXCEPTION 'TN_EXPENSE_EXCEEDS_BUDGET: % + % > %', total, NEW.amount, bud USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER expenses_budget_guard BEFORE INSERT OR UPDATE OF amount, milestone_id ON expenses
  FOR EACH ROW EXECUTE FUNCTION trg_expense_within_budget();

CREATE TABLE evidence (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  milestone_id      uuid        NOT NULL REFERENCES milestones (id) ON DELETE CASCADE,
  expense_id        uuid REFERENCES expenses (id) ON DELETE CASCADE,
  type              text        NOT NULL CHECK (type IN ('invoice', 'receipt', 'photo', 'report')),
  file_name         text        NOT NULL,
  file_url          text        NOT NULL,
  sha256            char(64)    NOT NULL,
  mime              text        NOT NULL CHECK (mime IN ('application/pdf', 'image/jpeg', 'image/png')),
  size_bytes        bigint      NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 10485760),
  is_duplicate_flag boolean     NOT NULL DEFAULT false,
  uploaded_by       uuid        NOT NULL REFERENCES users (id),
  created_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX evidence_milestone_idx ON evidence (milestone_id);
CREATE INDEX evidence_expense_idx   ON evidence (expense_id);
CREATE INDEX evidence_sha256_idx    ON evidence (sha256);

-- ---------------------------------------------------------------- M7 audit & score
CREATE TABLE audit_logs (
  id          bigserial PRIMARY KEY,
  actor_id    uuid,                         -- no FK: the log must outlive users
  actor_role  text,
  action      text        NOT NULL,
  entity_type text        NOT NULL,
  entity_id   text,
  before_json jsonb,
  after_json  jsonb,
  ip          text,
  prev_hash   char(64),                     -- filled by the hash chain in Phase 6
  row_hash    char(64),
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity_type, entity_id);
CREATE INDEX audit_logs_actor_idx  ON audit_logs (actor_id, created_at);

-- Append-only: no UPDATE, DELETE or TRUNCATE (FR-7.2).
CREATE OR REPLACE FUNCTION trg_audit_immutable() RETURNS trigger AS $$
BEGIN
  RAISE EXCEPTION 'TN_AUDIT_IMMUTABLE: audit_logs is append-only (% rejected)', TG_OP USING ERRCODE = 'insufficient_privilege';
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER audit_logs_no_update_delete BEFORE UPDATE OR DELETE ON audit_logs
  FOR EACH ROW EXECUTE FUNCTION trg_audit_immutable();
CREATE TRIGGER audit_logs_no_truncate BEFORE TRUNCATE ON audit_logs
  FOR EACH STATEMENT EXECUTE FUNCTION trg_audit_immutable();

CREATE TABLE transparency_scores (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  ngo_id         uuid        NOT NULL REFERENCES ngos (id) ON DELETE CASCADE,
  score          smallint CHECK (score BETWEEN 0 AND 100),   -- NULL = "New NGO"
  band           text        NOT NULL CHECK (band IN ('Excellent', 'Good', 'Needs improvement', 'Poor', 'New NGO')),
  breakdown_json jsonb       NOT NULL DEFAULT '{}'::jsonb,
  computed_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX transparency_scores_ngo_idx ON transparency_scores (ngo_id, computed_at DESC);

-- ---------------------------------------------------------------- M8 notifications
CREATE TABLE notifications (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  type       text        NOT NULL,
  title      text        NOT NULL,
  body       text        NOT NULL DEFAULT '',
  link       text,
  is_read    boolean     NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_idx ON notifications (user_id, is_read, created_at DESC);

CREATE TABLE email_outbox (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  to_email        text        NOT NULL,
  template        text        NOT NULL,
  payload         jsonb       NOT NULL DEFAULT '{}'::jsonb,
  status          text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
  attempts        integer     NOT NULL DEFAULT 0 CHECK (attempts >= 0 AND attempts <= 5),
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  last_error      text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  sent_at         timestamptz
);
CREATE INDEX email_outbox_due_idx ON email_outbox (status, next_attempt_at);

-- ---------------------------------------------------------------- reference data
INSERT INTO categories (name, slug) VALUES
  ('Healthcare',      'healthcare'),
  ('Education',       'education'),
  ('Animal Welfare',  'animal-welfare'),
  ('Eye-care',        'eye-care'),
  ('Child Welfare',   'child-welfare'),
  ('Food & Hunger',   'food-hunger'),
  ('Environment',     'environment'),
  ('Disaster Relief', 'disaster-relief')
ON CONFLICT DO NOTHING;
