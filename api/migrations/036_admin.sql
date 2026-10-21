-- Independent staff realm. No customer/provider principal can become staff.
CREATE TABLE admin_staff (
 id text PRIMARY KEY,
 name text NOT NULL CHECK(length(name) BETWEEN 1 AND 100),
 phone_key bytea NOT NULL UNIQUE,
 phone_cipher bytea NOT NULL,
 totp_cipher bytea NOT NULL,
 role text NOT NULL CHECK(role IN ('support','operations','verification','finance','trust','growth','analyst','auditor','super_admin')),
 active boolean NOT NULL DEFAULT true,
 last_totp_step bigint NOT NULL DEFAULT -1,
 mfa_failures integer NOT NULL DEFAULT 0,
 locked_until timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE admin_challenges (
 id text PRIMARY KEY,
 staff_id text REFERENCES admin_staff(id),
 phone_key bytea NOT NULL,
 ip_key bytea NOT NULL,
 device_key bytea NOT NULL,
 code_hash bytea NOT NULL,
 ready boolean NOT NULL DEFAULT false,
 otp_verified boolean NOT NULL DEFAULT false,
 consumed boolean NOT NULL DEFAULT false,
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 5),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '120 seconds'
);
CREATE INDEX admin_challenge_phone_rate ON admin_challenges(phone_key,created_at DESC);
CREATE INDEX admin_challenge_ip_rate ON admin_challenges(ip_key,created_at DESC);
CREATE TABLE admin_sessions (
 id text PRIMARY KEY,
 staff_id text NOT NULL REFERENCES admin_staff(id),
 token_hash bytea NOT NULL UNIQUE,
 device_key bytea NOT NULL,
 purpose text NOT NULL CHECK(length(purpose) BETWEEN 8 AND 500),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 last_seen_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 fresh_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz
);
CREATE INDEX admin_sessions_staff ON admin_sessions(staff_id) WHERE revoked_at IS NULL;
CREATE TABLE admin_cases (
 id text PRIMARY KEY,
 version bigint NOT NULL DEFAULT 1,
 title text NOT NULL CHECK(length(title) BETWEEN 3 AND 160),
 category text NOT NULL CHECK(category IN ('booking','payment','refund','payout','verification','login','safety','technical','marketing','privacy','other')),
 priority text NOT NULL CHECK(priority IN ('normal','high','urgent')),
 status text NOT NULL DEFAULT 'open' CHECK(status IN ('open','investigating','paused','escalated','resolved')),
 owner_id text REFERENCES admin_staff(id),
 entity_type text NOT NULL CHECK(entity_type IN ('businesses','customers','bookings','none')),
 entity_id text NOT NULL,
 due_at timestamptz,
 created_by text NOT NULL REFERENCES admin_staff(id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX admin_cases_queue ON admin_cases(status,priority,created_at DESC,id);
CREATE TABLE admin_case_events (
 id text PRIMARY KEY,
 case_id text NOT NULL REFERENCES admin_cases(id),
 actor_id text NOT NULL REFERENCES admin_staff(id),
 action text NOT NULL,
 reason text NOT NULL CHECK(length(reason) BETWEEN 8 AND 2000),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX admin_case_timeline ON admin_case_events(case_id,created_at,id);
CREATE TRIGGER admin_case_events_immutable BEFORE UPDATE OR DELETE ON admin_case_events
FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
CREATE INDEX admin_audit_search ON audit_entries(realm,created_at DESC,id DESC);
CREATE INDEX admin_bookings_global ON appointments(starts_at DESC,id DESC);
CREATE INDEX admin_bookings_customer ON appointments(customer_id,starts_at DESC,id DESC) WHERE customer_id IS NOT NULL;
