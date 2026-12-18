-- Read-only preflight for an authorized isolated legacy clone, before approving
-- a cohort. Returns counts only. No account IDs, attachments, financial amounts,
-- gateway references, provider names, message content or raw JSON are returned.
-- Run with an explicit read-only transaction and a statement timeout:
-- psql -v ON_ERROR_STOP=1 -c 'BEGIN READ ONLY; SET LOCAL statement_timeout = 15000' \
--   -f docs/two-business-types/cohort-counts.sql -c 'ROLLBACK'
WITH
  workspace AS (
    SELECT CASE to_jsonb(b)->>'business_type' WHEN 'salon' THEN 'salon'
             WHEN 'tattoo' THEN 'tattoo' ELSE 'migration_pending' END AS type,
           b.published, b.document->'services' AS services
    FROM businesses AS b
  ),
  services AS (
    SELECT j.s->'archived' = 'true'::jsonb AS archived,
           j.s->'approval_required' = 'true'::jsonb AS approval
    FROM workspace AS w
    CROSS JOIN LATERAL jsonb_array_elements(
      CASE WHEN jsonb_typeof(w.services)='array' THEN w.services ELSE '[]'::jsonb END
    ) AS j(s)
  ),
  counts AS (
    SELECT 'workspace' AS area, type || '/' || published::text AS class, count(*) AS total
    FROM workspace GROUP BY type,published
    UNION ALL SELECT 'service','archived',count(*) FROM services WHERE archived
    UNION ALL SELECT 'service','active',count(*) FROM services WHERE archived IS NOT TRUE
    UNION ALL SELECT 'service','active_legacy_approval',count(*) FROM services WHERE archived IS NOT TRUE AND approval
    UNION ALL SELECT 'grant',source_kind || '/' || state || '/' ||
        CASE WHEN starts_at <= statement_timestamp() AND ends_at > statement_timestamp() THEN 'current' ELSE 'outside' END, count(*)
        FROM subscription_grants GROUP BY 2
    UNION ALL SELECT 'booking_request',state,count(*) FROM booking_requests GROUP BY state
    UNION ALL SELECT 'occupancy','held',count(*) FROM appointments WHERE status='held'
    UNION ALL SELECT 'gateway_payment',purpose || '/' || state,count(*) FROM money_payments GROUP BY 2
    UNION ALL SELECT 'gateway_callback','legacy_unresolved_reference',count(*) FROM money_payments
        WHERE purpose <> 'subscription' AND token IS NOT NULL AND state NOT IN ('paid','failed')
    UNION ALL SELECT 'gateway_outgoing',kind || '/' || state,count(*) FROM money_outgoing GROUP BY 2
    UNION ALL SELECT 'legacy_balance','customer_nonzero',count(*) FROM money_accounts WHERE id LIKE 'customer:%' AND balance<>0
    UNION ALL SELECT 'legacy_balance','provider_nonzero',count(*) FROM money_accounts WHERE id LIKE 'provider:%' AND balance<>0
    UNION ALL SELECT 'legacy_balance','booking_escrow_nonzero',count(*) FROM money_accounts WHERE id LIKE 'booking:%' AND balance<>0
    UNION ALL SELECT 'legacy_balance','booking_lot_not_returned',count(*) FROM money_booking_lots WHERE NOT returned
    UNION ALL SELECT 'app_job',kind || '/' || state,count(*) FROM jobs WHERE state IN ('queued','running','dead') GROUP BY 2
    UNION ALL SELECT 'sms_event',state,count(*) FROM sms_notification_events GROUP BY state
    UNION ALL SELECT 'sms_notice',state,count(*) FROM sms_notices GROUP BY state
    UNION ALL SELECT 'sms_campaign_recipient',state,count(*) FROM sms_recipients GROUP BY state
  )
SELECT area, class, total FROM counts ORDER BY area, class;
