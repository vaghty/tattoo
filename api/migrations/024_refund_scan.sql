-- One bounded vendor page per worker attempt; survives restarts and large history.
CREATE TABLE money_refund_scans (
 outgoing_id text PRIMARY KEY REFERENCES money_outgoing(id),
 page integer NOT NULL DEFAULT 1 CHECK(page>0),
 through_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 matches jsonb NOT NULL DEFAULT '[]'
);
