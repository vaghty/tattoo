CREATE TABLE sms_permissions (
 business_id text NOT NULL REFERENCES businesses(id),
 phone_key bytea NOT NULL,
 consent boolean NOT NULL DEFAULT false,
 opted_out boolean NOT NULL DEFAULT false,
 source text NOT NULL DEFAULT '',
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(business_id,phone_key)
);
CREATE TABLE sms_campaigns (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 provider_id bigint NOT NULL REFERENCES providers(id),
 title text NOT NULL CHECK(length(title) BETWEEN 1 AND 100),
 message text NOT NULL CHECK(length(message) BETWEEN 1 AND 1000),
 client_ids jsonb NOT NULL,
 state text NOT NULL DEFAULT 'draft' CHECK(state IN ('draft','sending','complete','review')),
 version bigint NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX sms_campaigns_owner ON sms_campaigns(provider_id,created_at DESC);
CREATE TABLE sms_recipients (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 campaign_id text NOT NULL REFERENCES sms_campaigns(id),
 client_id text NOT NULL REFERENCES shop_clients(id),
 phone_key bytea NOT NULL,
 phone_cipher bytea NOT NULL,
 message text NOT NULL,
 segments integer NOT NULL CHECK(segments BETWEEN 1 AND 30),
 unsubscribe_token text NOT NULL UNIQUE,
 state text NOT NULL DEFAULT 'queued' CHECK(state IN ('queued','submitting','accepted','delivered','undelivered','rejected','review')),
 external_id bigint,
 accepted_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(campaign_id,phone_key)
);
CREATE INDEX sms_recipients_work ON sms_recipients(updated_at,id) WHERE state IN ('queued','submitting','accepted');
