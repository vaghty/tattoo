-- Add a terminal delivery outcome distinct from policy suppression. Existing
-- delivery states and all historical migration checksums remain unchanged.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';
ALTER TABLE notification_push_deliveries DROP CONSTRAINT notification_push_deliveries_state_check;
ALTER TABLE notification_push_deliveries ADD CONSTRAINT notification_push_deliveries_state_check
 CHECK(state IN ('pending','sent','suppressed','invalid','failed')) NOT VALID;
ALTER TABLE notification_push_deliveries VALIDATE CONSTRAINT notification_push_deliveries_state_check;

-- This deployment supports one configured Firebase project. The singleton is
-- therefore a conservative lane-wide quota/configuration circuit shared by all
-- replicas, without storing a project credential, token or recipient.
CREATE TABLE notification_push_control (
 lane text PRIMARY KEY CHECK(lane='fcm'),
 blocked_until timestamptz NOT NULL DEFAULT 'epoch',
 probe_until timestamptz NOT NULL DEFAULT 'epoch',
 probe_token text NOT NULL DEFAULT '',
 last_error_code text NOT NULL DEFAULT '',
 CHECK((probe_token='')=(probe_until='epoch'::timestamptz)),
 CHECK(last_error_code IN ('','push.rate_limited','push.transient','push.ambiguous','push.oauth_unavailable','push.configuration','push.project_mismatch'))
);
INSERT INTO notification_push_control(lane) VALUES('fcm');
