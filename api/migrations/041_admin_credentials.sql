-- Staff password credentials are separate from customer/provider identities.
-- Password-only login cannot mint a session: enrolled TOTP is still mandatory.
ALTER TABLE admin_staff ALTER COLUMN phone_key DROP NOT NULL;
ALTER TABLE admin_staff ALTER COLUMN phone_cipher DROP NOT NULL;
CREATE TABLE admin_credentials (
 staff_id text PRIMARY KEY REFERENCES admin_staff(id),
 username text NOT NULL UNIQUE CHECK(username ~ '^[a-z][a-z0-9_.-]{2,63}$'),
 password_hash text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE admin_login_attempts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 username_key bytea NOT NULL,
 ip_key bytea NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX admin_login_username_rate ON admin_login_attempts(username_key,created_at DESC);
CREATE INDEX admin_login_ip_rate ON admin_login_attempts(ip_key,created_at DESC);
-- Historical column otp_verified records primary-factor proof. Password
-- challenges set it only after Argon2id succeeds and cannot verify as SMS OTP.
ALTER TABLE admin_challenges ADD COLUMN primary_method text NOT NULL DEFAULT 'sms'
 CHECK(primary_method IN ('sms','password'));
CREATE TABLE admin_bootstrap (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 staff_id text NOT NULL REFERENCES admin_staff(id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
