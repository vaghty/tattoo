-- Expressed interest is not a subscription or promotional-message permission.
CREATE TABLE provider_plan_interest (
 provider_id bigint NOT NULL REFERENCES providers(id),
 plan text NOT NULL CHECK (plan IN ('pro','enterprise')),
 interested boolean NOT NULL,
 notice_version text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(provider_id,plan)
);
