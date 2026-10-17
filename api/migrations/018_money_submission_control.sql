-- Freeze only new outgoing authorizations; unknown/submitted work still inquires.
CREATE TABLE money_submission_control (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 frozen boolean NOT NULL DEFAULT false,
 version bigint NOT NULL DEFAULT 0 CHECK(version>=0),
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
INSERT INTO money_submission_control(singleton) VALUES(true);

-- One immutable command result and one ordinary audit entry commit with control.
CREATE TABLE money_submission_changes (
 request_id text PRIMARY KEY CHECK(length(request_id) BETWEEN 8 AND 128),
 audit_id bigint NOT NULL UNIQUE REFERENCES audit_entries(id),
 operator_label text NOT NULL CHECK(length(operator_label) BETWEEN 1 AND 128),
 reason text NOT NULL CHECK(length(reason) BETWEEN 8 AND 500),
 prior_frozen boolean NOT NULL,
 new_frozen boolean NOT NULL,
 prior_version bigint NOT NULL CHECK(prior_version>=0),
 new_version bigint NOT NULL UNIQUE CHECK(new_version=prior_version+1),
 changed_at timestamptz NOT NULL
);
CREATE TRIGGER money_submission_changes_append_only
 BEFORE UPDATE OR DELETE ON money_submission_changes
 FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
