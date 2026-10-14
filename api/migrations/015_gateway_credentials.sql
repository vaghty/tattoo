-- Rotating gateway credentials must survive restarts and be shared by workers.
CREATE TABLE money_credentials (
 business text PRIMARY KEY,
 protected_data bytea NOT NULL,
 expires_at timestamptz NOT NULL,
 rotating boolean NOT NULL DEFAULT false,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
