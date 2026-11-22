-- Run in a dedicated psql session as an operator with full read visibility.
\set ON_ERROR_STOP on
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;
SET LOCAL row_security = off;
SET LOCAL statement_timeout = '15s';
SET LOCAL lock_timeout = '2s';

WITH legacy_offers AS (
    SELECT catalogue_version, offer_id FROM subscription_offers
    WHERE plan = 'basic' AND price_rial > 0
), legacy_orders AS (
    SELECT o.id, o.business_id, o.state FROM subscription_orders o
    JOIN legacy_offers USING (catalogue_version, offer_id)
), rights AS (
    SELECT g.* FROM subscription_grants g
    WHERE g.source_order_id IN (SELECT id FROM legacy_orders)
       OR g.source_order_id IS NULL -- manual and transition rights need separate review
)
SELECT
    (SELECT count(*) FROM legacy_offers) AS paid_basic_offers,
    (SELECT count(*) FROM legacy_orders) AS historical_orders,
    (SELECT count(DISTINCT business_id) FROM legacy_orders) AS ordering_businesses,
    (SELECT count(*) FROM legacy_orders WHERE state IN ('awaiting_payment','review')) AS unresolved_orders,
    (SELECT count(*) FROM subscription_captures WHERE order_id IN (SELECT id FROM legacy_orders)) AS captures,
    (SELECT coalesce(sum(captured_rial),0) FROM subscription_captures WHERE order_id IN (SELECT id FROM legacy_orders)) AS captured_rial,
    count(*) AS grants_to_inventory,
    count(*) FILTER (WHERE source_order_id IS NULL) AS unattributed_grants,
    count(*) FILTER (WHERE state = 'pending_policy') AS pending_policy_grants,
    count(*) FILTER (WHERE state = 'active' AND ends_at > CURRENT_TIMESTAMP) AS unexpired_grants,
    count(DISTINCT business_id) FILTER (WHERE state = 'pending_policy'
        OR (state = 'active' AND ends_at > CURRENT_TIMESTAMP)) AS businesses_with_outstanding_rights
FROM rights;
ROLLBACK;
