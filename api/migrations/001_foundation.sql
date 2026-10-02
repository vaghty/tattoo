CREATE TABLE command_results (
    realm text NOT NULL CHECK (realm IN ('customer','provider','admin')),
    actor_id text NOT NULL,
    operation text NOT NULL,
    logical_key text NOT NULL CHECK (length(logical_key) BETWEEN 8 AND 128),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    state text NOT NULL CHECK (state IN ('in_flight','complete')),
    status_code integer,
    response jsonb,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (realm, actor_id, operation, logical_key),
    CHECK ((state = 'in_flight' AND status_code IS NULL AND response IS NULL)
        OR (state = 'complete' AND status_code BETWEEN 200 AND 299 AND response IS NOT NULL))
);

CREATE TABLE jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind text NOT NULL,
    dedupe_key text NOT NULL UNIQUE,
    payload jsonb NOT NULL,
    state text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued','running','complete','dead')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts integer NOT NULL DEFAULT 5 CHECK (max_attempts BETWEEN 1 AND 20),
    available_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    lease_until timestamptz,
    lease_token text,
    last_error_code text,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    completed_at timestamptz,
    CHECK ((state = 'running' AND lease_until IS NOT NULL AND lease_token IS NOT NULL)
        OR (state <> 'running' AND lease_until IS NULL AND lease_token IS NULL))
);
CREATE INDEX jobs_claim ON jobs (available_at, id) WHERE state IN ('queued','running');

CREATE TABLE audit_entries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    realm text NOT NULL CHECK (realm IN ('customer','provider','admin','system')),
    actor_id text NOT NULL,
    action text NOT NULL,
    resource_id text NOT NULL,
    reason text NOT NULL,
    request_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE FUNCTION prevent_audit_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit entries are append only';
END;
$$;
CREATE TRIGGER audit_append_only BEFORE UPDATE OR DELETE ON audit_entries
FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
