-- Schema integrity tests for 000001_init_schema (AC2.3). Run after the migration:
--   psql -v ON_ERROR_STOP=1 -f backend/tests/sql/schema_test.sql
-- Everything runs in one transaction that is rolled back, so the database stays clean.
BEGIN;

CREATE FUNCTION pg_temp.expect_fail(label text, stmt text, expected text) RETURNS void AS $$
DECLARE ok boolean := false;
BEGIN
  BEGIN
    EXECUTE stmt;
  EXCEPTION WHEN OTHERS THEN
    IF position(expected IN SQLERRM) > 0 THEN
      ok := true;
    ELSE
      RAISE EXCEPTION 'TEST FAILED [%]: wrong error. expected "%", got "%"', label, expected, SQLERRM;
    END IF;
  END;
  IF NOT ok THEN
    RAISE EXCEPTION 'TEST FAILED [%]: statement unexpectedly succeeded', label;
  END IF;
  RAISE NOTICE 'PASS  %', label;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION pg_temp.expect_ok(label text, stmt text) RETURNS void AS $$
BEGIN
  EXECUTE stmt;
  RAISE NOTICE 'PASS  %', label;
EXCEPTION WHEN OTHERS THEN
  RAISE EXCEPTION 'TEST FAILED [%]: should succeed but got "%"', label, SQLERRM;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION pg_temp.expect_true(label text, cond boolean) RETURNS void AS $$
BEGIN
  IF cond IS NOT TRUE THEN RAISE EXCEPTION 'TEST FAILED [%]', label; END IF;
  RAISE NOTICE 'PASS  %', label;
END;
$$ LANGUAGE plpgsql;

-- ---------------------------------------------------------------- reference data
SELECT pg_temp.expect_true('8 categories seeded', (SELECT count(*) FROM categories) = 8);
SELECT pg_temp.expect_true('receipt number format TN-YYYY-000001', next_receipt_no() ~ '^TN-[0-9]{4}-[0-9]{6}$');

-- ---------------------------------------------------------------- users
INSERT INTO users (id, name, email, password_hash, role) VALUES
  ('00000000-0000-0000-0000-000000000001', 'Donor One',  'donor@example.com', 'x', 'donor'),
  ('00000000-0000-0000-0000-000000000002', 'NGO Admin',  'ngo@example.com',   'x', 'ngo_admin'),
  ('00000000-0000-0000-0000-000000000003', 'Admin',      'admin@example.com', 'x', 'platform_admin');

SELECT pg_temp.expect_fail('email unique (case-insensitive)',
  $q$INSERT INTO users (name,email,password_hash,role) VALUES ('Dup','DONOR@Example.com','x','donor')$q$, 'unique constraint');
SELECT pg_temp.expect_fail('role must be a known role',
  $q$INSERT INTO users (name,email,password_hash,role) VALUES ('Bad','bad@example.com','x','superuser')$q$, 'check constraint');
SELECT pg_temp.expect_fail('blank name rejected',
  $q$INSERT INTO users (name,email,password_hash,role) VALUES ('  ','blank@example.com','x','donor')$q$, 'check constraint');

-- ---------------------------------------------------------------- NGO
INSERT INTO ngos (id, owner_user_id, name, registration_no)
VALUES ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000002', 'Helping Hands', 'REG-001');

SELECT pg_temp.expect_fail('NGO registration_no unique',
  $q$INSERT INTO ngos (owner_user_id,name,registration_no) VALUES ('00000000-0000-0000-0000-000000000003','Other','REG-001')$q$, 'ngos_registration_no_key');
SELECT pg_temp.expect_fail('one NGO per owner (migration 2)',
  $q$INSERT INTO ngos (owner_user_id,name,registration_no) VALUES ('00000000-0000-0000-0000-000000000002','Second NGO','REG-777')$q$, 'ngos_owner_uq');
SELECT pg_temp.expect_ok('users.last_failed_login_at exists (migration 2)',
  $q$UPDATE users SET last_failed_login_at = now() WHERE id = '00000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('NGO rejected without reason',
  $q$UPDATE ngos SET status='rejected' WHERE id='10000000-0000-0000-0000-000000000001'$q$, 'ngos_reject_needs_reason');
SELECT pg_temp.expect_ok('NGO rejected with reason',
  $q$UPDATE ngos SET status='rejected', review_note='Documents unreadable' WHERE id='10000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('NGO unknown status',
  $q$UPDATE ngos SET status='banana' WHERE id='10000000-0000-0000-0000-000000000001'$q$, 'check constraint');
SELECT pg_temp.expect_fail('NGO owner FK',
  $q$INSERT INTO ngos (owner_user_id,name,registration_no) VALUES (gen_random_uuid(),'Ghost','REG-002')$q$, 'foreign key');

SELECT pg_temp.expect_fail('document larger than 10 MB',
  $q$INSERT INTO ngo_documents (ngo_id,doc_type,file_name,file_url,sha256,mime,size_bytes) VALUES ('10000000-0000-0000-0000-000000000001','reg','a.pdf','u',repeat('a',64),'application/pdf',10485761)$q$, 'check constraint');
SELECT pg_temp.expect_fail('document with disallowed MIME',
  $q$INSERT INTO ngo_documents (ngo_id,doc_type,file_name,file_url,sha256,mime,size_bytes) VALUES ('10000000-0000-0000-0000-000000000001','reg','a.exe','u',repeat('a',64),'application/x-msdownload',100)$q$, 'check constraint');
SELECT pg_temp.expect_ok('document within limits',
  $q$INSERT INTO ngo_documents (ngo_id,doc_type,file_name,file_url,sha256,mime,size_bytes) VALUES ('10000000-0000-0000-0000-000000000001','reg','a.pdf','u',repeat('a',64),'application/pdf',10485760)$q$);

-- ---------------------------------------------------------------- campaigns
SELECT pg_temp.expect_fail('campaign refused for unverified NGO',
  $q$INSERT INTO campaigns (ngo_id,category_id,title,target_amount,end_date)
     SELECT '10000000-0000-0000-0000-000000000001', id, 'T', 1000, current_date + 30 FROM categories LIMIT 1$q$, 'TN_NGO_NOT_VERIFIED');

UPDATE ngos SET status='verified', review_note=NULL, verified_at=now() WHERE id='10000000-0000-0000-0000-000000000001';

INSERT INTO campaigns (id, ngo_id, category_id, title, target_amount, end_date)
SELECT '20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', id, 'Eye camp', 100000, current_date + 60
FROM categories WHERE slug = 'eye-care';

SELECT pg_temp.expect_fail('campaign target must be positive',
  $q$INSERT INTO campaigns (ngo_id,category_id,title,target_amount,end_date)
     SELECT '10000000-0000-0000-0000-000000000001', id, 'T', 0, current_date + 30 FROM categories LIMIT 1$q$, 'check constraint');
SELECT pg_temp.expect_fail('campaign end date before start date',
  $q$INSERT INTO campaigns (ngo_id,category_id,title,target_amount,end_date)
     SELECT '10000000-0000-0000-0000-000000000001', id, 'T', 10, current_date - 1 FROM categories LIMIT 1$q$, 'campaigns_dates_ok');
SELECT pg_temp.expect_fail('raised amount cannot be negative',
  $q$UPDATE campaigns SET raised_amount = -1 WHERE id='20000000-0000-0000-0000-000000000001'$q$, 'check constraint');
SELECT pg_temp.expect_fail('campaign unknown status',
  $q$UPDATE campaigns SET status='paused' WHERE id='20000000-0000-0000-0000-000000000001'$q$, 'check constraint');
SELECT pg_temp.expect_fail('campaign category FK',
  $q$INSERT INTO campaigns (ngo_id,category_id,title,target_amount,end_date) VALUES ('10000000-0000-0000-0000-000000000001', gen_random_uuid(), 'T', 10, current_date + 1)$q$, 'foreign key');
SELECT pg_temp.expect_fail('tier amount must be positive',
  $q$INSERT INTO donation_tiers (campaign_id,label,amount) VALUES ('20000000-0000-0000-0000-000000000001','Free',0)$q$, 'check constraint');

-- ---------------------------------------------------------------- donations
SELECT pg_temp.expect_fail('donation amount zero rejected',
  $q$INSERT INTO donations (donor_id,campaign_id,amount) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',0)$q$, 'check constraint');
SELECT pg_temp.expect_fail('donation amount negative rejected',
  $q$INSERT INTO donations (donor_id,campaign_id,amount) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',-5)$q$, 'check constraint');
SELECT pg_temp.expect_fail('successful donation needs receipt and paid_at',
  $q$INSERT INTO donations (donor_id,campaign_id,amount,status) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',500,'success')$q$, 'donations_success_has_receipt');
SELECT pg_temp.expect_fail('donation donor FK',
  $q$INSERT INTO donations (donor_id,campaign_id,amount) VALUES (gen_random_uuid(),'20000000-0000-0000-0000-000000000001',500)$q$, 'foreign key');

INSERT INTO donations (id, donor_id, campaign_id, amount, status, gateway_payment_id, receipt_no, paid_at)
VALUES ('30000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 5000.50, 'success', 'pay_1', next_receipt_no(), now());

SELECT pg_temp.expect_fail('gateway payment id never reused',
  $q$INSERT INTO donations (donor_id,campaign_id,amount,status,gateway_payment_id,receipt_no,paid_at)
     VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',100,'success','pay_1',next_receipt_no(),now())$q$, 'unique constraint');
SELECT pg_temp.expect_ok('two donations without payment id are allowed',
  $q$INSERT INTO donations (donor_id,campaign_id,amount) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',100),('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',200)$q$);
SELECT pg_temp.expect_true('money keeps 2 decimals exactly', (SELECT amount FROM donations WHERE id='30000000-0000-0000-0000-000000000001') = 5000.50);
SELECT pg_temp.expect_fail('gateway order id never reused (migration 3)',
  $q$INSERT INTO donations (donor_id,campaign_id,amount,gateway_order_id) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',100,'order_X'),('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',100,'order_X')$q$, 'donations_gateway_order_uq');
SELECT pg_temp.expect_fail('donation above the test-mode ceiling (migration 3)',
  $q$INSERT INTO donations (donor_id,campaign_id,amount) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',1000000.01)$q$, 'donations_amount_max');
SELECT pg_temp.expect_ok('donation at the ceiling is fine',
  $q$INSERT INTO donations (donor_id,campaign_id,amount) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',1000000)$q$);
SELECT pg_temp.expect_ok('refund id column exists (migration 3)',
  $q$UPDATE donations SET gateway_refund_id = 'rfnd_1' WHERE id = '30000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('subscription above the ceiling (migration 3)',
  $q$INSERT INTO subscriptions (donor_id,campaign_id,amount,next_charge_at) VALUES ('00000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',2000000,now())$q$, 'subscriptions_amount_max');
SELECT pg_temp.expect_fail('allocation amount must be positive',
  $q$INSERT INTO allocations (donation_id,campaign_id,amount) VALUES ('30000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',0)$q$, 'check constraint');
SELECT pg_temp.expect_fail('released allocation needs released_at',
  $q$INSERT INTO allocations (donation_id,campaign_id,amount,status) VALUES ('30000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001',10,'released')$q$, 'allocations_released_has_time');

-- ---------------------------------------------------------------- milestones
INSERT INTO milestones (id, campaign_id, seq, title, budget)
VALUES ('40000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 1, 'Screening', 60000);

SELECT pg_temp.expect_fail('milestone seq unique per campaign',
  $q$INSERT INTO milestones (campaign_id,seq,title,budget) VALUES ('20000000-0000-0000-0000-000000000001',1,'Dup',1)$q$, 'unique constraint');
SELECT pg_temp.expect_fail('milestone budgets cannot exceed campaign target',
  $q$INSERT INTO milestones (campaign_id,seq,title,budget) VALUES ('20000000-0000-0000-0000-000000000001',2,'Too big',40000.01)$q$, 'TN_MILESTONE_BUDGET_EXCEEDS_TARGET');
SELECT pg_temp.expect_ok('milestone budgets exactly equal to target are allowed',
  $q$INSERT INTO milestones (campaign_id,seq,title,budget) VALUES ('20000000-0000-0000-0000-000000000001',2,'Surgeries',40000)$q$);
SELECT pg_temp.expect_fail('milestone budget must be positive',
  $q$UPDATE milestones SET budget = 0 WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'check constraint');

SELECT pg_temp.expect_fail('transition planned -> verified is illegal',
  $q$UPDATE milestones SET status='verified' WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'TN_ILLEGAL_TRANSITION');
SELECT pg_temp.expect_fail('transition planned -> submitted is illegal',
  $q$UPDATE milestones SET status='submitted' WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'TN_ILLEGAL_TRANSITION');
SELECT pg_temp.expect_ok('transition planned -> in_progress',
  $q$UPDATE milestones SET status='in_progress' WHERE id='40000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('transition in_progress -> verified is illegal',
  $q$UPDATE milestones SET status='verified' WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'TN_ILLEGAL_TRANSITION');

-- ---------------------------------------------------------------- expenses
SELECT pg_temp.expect_fail('expense amount must be positive',
  $q$INSERT INTO expenses (milestone_id,amount,vendor,spent_on,created_by) VALUES ('40000000-0000-0000-0000-000000000001',0,'V',current_date,'00000000-0000-0000-0000-000000000002')$q$, 'check constraint');
SELECT pg_temp.expect_ok('expense within budget',
  $q$INSERT INTO expenses (id,milestone_id,amount,vendor,spent_on,created_by) VALUES ('50000000-0000-0000-0000-000000000001','40000000-0000-0000-0000-000000000001',50000,'Vendor A',current_date,'00000000-0000-0000-0000-000000000002')$q$);
SELECT pg_temp.expect_fail('expenses above milestone budget are rejected',
  $q$INSERT INTO expenses (milestone_id,amount,vendor,spent_on,created_by) VALUES ('40000000-0000-0000-0000-000000000001',10000.01,'Vendor B',current_date,'00000000-0000-0000-0000-000000000002')$q$, 'TN_EXPENSE_EXCEEDS_BUDGET');
SELECT pg_temp.expect_ok('expense reaching exactly the budget is allowed',
  $q$INSERT INTO expenses (milestone_id,amount,vendor,spent_on,created_by) VALUES ('40000000-0000-0000-0000-000000000001',10000,'Vendor B',current_date,'00000000-0000-0000-0000-000000000002')$q$);
SELECT pg_temp.expect_fail('raising an existing expense above budget is rejected',
  $q$UPDATE expenses SET amount = 50000.01 WHERE id='50000000-0000-0000-0000-000000000001'$q$, 'TN_EXPENSE_EXCEEDS_BUDGET');

SELECT pg_temp.expect_fail('evidence type must be known',
  $q$INSERT INTO evidence (milestone_id,expense_id,type,file_name,file_url,sha256,mime,size_bytes,uploaded_by) VALUES ('40000000-0000-0000-0000-000000000001','50000000-0000-0000-0000-000000000001','selfie','a.png','u',repeat('b',64),'image/png',10,'00000000-0000-0000-0000-000000000002')$q$, 'check constraint');
SELECT pg_temp.expect_ok('evidence accepted',
  $q$INSERT INTO evidence (milestone_id,expense_id,type,file_name,file_url,sha256,mime,size_bytes,uploaded_by) VALUES ('40000000-0000-0000-0000-000000000001','50000000-0000-0000-0000-000000000001','invoice','a.png','u',repeat('b',64),'image/png',10,'00000000-0000-0000-0000-000000000002')$q$);

-- submit, reject (reason mandatory), fix, resubmit, verify
SELECT pg_temp.expect_ok('transition in_progress -> submitted',
  $q$UPDATE milestones SET status='submitted' WHERE id='40000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('rejection without a reason',
  $q$UPDATE milestones SET status='rejected' WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'milestones_reject_needs_reason');
SELECT pg_temp.expect_ok('transition submitted -> rejected (with reason)',
  $q$UPDATE milestones SET status='rejected', review_note='Invoice unclear', rejection_count = rejection_count + 1 WHERE id='40000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('transition rejected -> submitted is illegal',
  $q$UPDATE milestones SET status='submitted' WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'TN_ILLEGAL_TRANSITION');
SELECT pg_temp.expect_ok('transition rejected -> in_progress',
  $q$UPDATE milestones SET status='in_progress', review_note=NULL WHERE id='40000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_ok('resubmit', $q$UPDATE milestones SET status='submitted' WHERE id='40000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_ok('transition submitted -> verified',
  $q$UPDATE milestones SET status='verified', verified_by='00000000-0000-0000-0000-000000000003', verified_at=now() WHERE id='40000000-0000-0000-0000-000000000001'$q$);
SELECT pg_temp.expect_fail('verified is final (verified -> in_progress)',
  $q$UPDATE milestones SET status='in_progress' WHERE id='40000000-0000-0000-0000-000000000001'$q$, 'TN_ILLEGAL_TRANSITION');
SELECT pg_temp.expect_true('rejection_count tracked', (SELECT rejection_count FROM milestones WHERE id='40000000-0000-0000-0000-000000000001') = 1);

SELECT pg_temp.expect_ok('allocation released with timestamp',
  $q$INSERT INTO allocations (donation_id,campaign_id,milestone_id,amount,status,released_at) VALUES ('30000000-0000-0000-0000-000000000001','20000000-0000-0000-0000-000000000001','40000000-0000-0000-0000-000000000001',3000,'released',now())$q$);

-- ---------------------------------------------------------------- audit log immutability (NFR-I3)
INSERT INTO audit_logs (actor_id, actor_role, action, entity_type, entity_id, after_json)
VALUES ('00000000-0000-0000-0000-000000000003', 'platform_admin', 'ngo.approve', 'ngo', '10000000-0000-0000-0000-000000000001', '{"status":"verified"}');

SELECT pg_temp.expect_true('audit row inserted', (SELECT count(*) FROM audit_logs) = 1);
SELECT pg_temp.expect_fail('audit UPDATE rejected', $q$UPDATE audit_logs SET action='tampered'$q$, 'TN_AUDIT_IMMUTABLE');
SELECT pg_temp.expect_fail('audit DELETE rejected', $q$DELETE FROM audit_logs$q$, 'TN_AUDIT_IMMUTABLE');
SELECT pg_temp.expect_fail('audit TRUNCATE rejected', $q$TRUNCATE audit_logs$q$, 'TN_AUDIT_IMMUTABLE');
SELECT pg_temp.expect_true('audit row unchanged after attempts', (SELECT action FROM audit_logs LIMIT 1) = 'ngo.approve');

-- ---------------------------------------------------------------- misc
SELECT pg_temp.expect_fail('score must be 0..100',
  $q$INSERT INTO transparency_scores (ngo_id,score,band) VALUES ('10000000-0000-0000-0000-000000000001',101,'Excellent')$q$, 'check constraint');
SELECT pg_temp.expect_ok('New NGO score may be NULL',
  $q$INSERT INTO transparency_scores (ngo_id,score,band) VALUES ('10000000-0000-0000-0000-000000000001',NULL,'New NGO')$q$);
SELECT pg_temp.expect_fail('outbox attempts capped at 5',
  $q$INSERT INTO email_outbox (to_email,template,attempts) VALUES ('a@b.c','receipt',6)$q$, 'check constraint');
SELECT pg_temp.expect_fail('refresh token hash unique',
  $q$INSERT INTO refresh_tokens (user_id,family_id,token_hash,expires_at) VALUES ('00000000-0000-0000-0000-000000000001',gen_random_uuid(),'h',now()+interval '1 day'),('00000000-0000-0000-0000-000000000001',gen_random_uuid(),'h',now()+interval '1 day')$q$, 'unique constraint');
ROLLBACK;
\echo ALL SQL SCHEMA TESTS PASSED
