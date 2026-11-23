-- Support staff reads across all publication and grant states.
SET LOCAL lock_timeout = '3s';
CREATE INDEX subscription_grants_business_cursor ON subscription_grants (business_id, id DESC);
CREATE INDEX businesses_registered_at_id ON businesses (created_at, id);
