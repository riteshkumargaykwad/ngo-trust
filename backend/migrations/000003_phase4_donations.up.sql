-- Phase 4: donations, allocations, refunds, recurring gifts.

-- Gateway order ids are unique, so a webhook can find its donation and an order is never reused.
CREATE UNIQUE INDEX donations_gateway_order_uq ON donations (gateway_order_id) WHERE gateway_order_id IS NOT NULL;

-- Id of the refund at the payment gateway (FR-4.9).
ALTER TABLE donations ADD COLUMN gateway_refund_id text;

-- Test-mode ceiling per donation: INR 10,00,000 (the API enforces the same limit).
ALTER TABLE donations ADD CONSTRAINT donations_amount_max CHECK (amount <= 1000000);
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_amount_max CHECK (amount <= 1000000);

-- A donor sees their own donations newest first (already indexed by donor and date); the
-- recurring job looks up a subscription's donations.
CREATE INDEX donations_subscription_idx ON donations (subscription_id) WHERE subscription_id IS NOT NULL;

-- Allocations of a refunded donation are reversed, never deleted; this speeds up that update.
CREATE INDEX allocations_donation_status_idx ON allocations (donation_id, status);
