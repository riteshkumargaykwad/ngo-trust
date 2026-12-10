DROP INDEX IF EXISTS allocations_donation_status_idx;
DROP INDEX IF EXISTS donations_subscription_idx;
ALTER TABLE subscriptions DROP CONSTRAINT IF EXISTS subscriptions_amount_max;
ALTER TABLE donations DROP CONSTRAINT IF EXISTS donations_amount_max;
ALTER TABLE donations DROP COLUMN IF EXISTS gateway_refund_id;
DROP INDEX IF EXISTS donations_gateway_order_uq;
