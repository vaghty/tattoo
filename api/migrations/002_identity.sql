CREATE TABLE customers (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 public_id text NOT NULL UNIQUE,
 phone_key bytea NOT NULL UNIQUE,
 phone_cipher bytea NOT NULL,
 name text NOT NULL DEFAULT '' CHECK (length(name)<=100),
 version bigint NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE providers (LIKE customers INCLUDING ALL);
CREATE TABLE otp_challenges (
 id text PRIMARY KEY,
 realm text NOT NULL CHECK (realm IN ('customer','provider')),
 phone_key bytea NOT NULL,
 phone_cipher bytea NOT NULL,
 ip_key bytea NOT NULL,
 code_hash bytea NOT NULL,
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 5),
 ready boolean NOT NULL DEFAULT false,
 consumed boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '120 seconds'
);
CREATE INDEX otp_phone_rate ON otp_challenges(phone_key,created_at DESC);
CREATE INDEX otp_ip_rate ON otp_challenges(ip_key,created_at DESC);
CREATE TABLE auth_sessions (
 id text PRIMARY KEY,
 realm text NOT NULL CHECK (realm IN ('customer','provider')),
 customer_id bigint REFERENCES customers(id),
 provider_id bigint REFERENCES providers(id),
 access_hash bytea NOT NULL UNIQUE,
 access_expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '15 minutes',
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '30 days',
 revoked_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK ((realm='customer' AND customer_id IS NOT NULL AND provider_id IS NULL) OR (realm='provider' AND provider_id IS NOT NULL AND customer_id IS NULL))
);
CREATE TABLE auth_refresh_tokens (
 token_hash bytea PRIMARY KEY,
 session_id text NOT NULL REFERENCES auth_sessions(id),
 used_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX auth_refresh_session ON auth_refresh_tokens(session_id);
