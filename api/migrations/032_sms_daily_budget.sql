-- A definitely unsubmitted/rejected message can resume on a later day with
-- the same vendor identity. Count its authorization in that day's budget too.
ALTER TABLE sms_authorizations ADD COLUMN budget_day date GENERATED ALWAYS AS ((created_at AT TIME ZONE 'Asia/Tehran')::date) STORED;
ALTER TABLE sms_authorizations DROP CONSTRAINT sms_authorizations_pkey;
ALTER TABLE sms_authorizations ADD PRIMARY KEY(local_id,budget_day);
