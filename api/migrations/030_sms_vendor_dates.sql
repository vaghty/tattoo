ALTER TABLE sms_costs ADD COLUMN vendor_date timestamptz;
ALTER TABLE sms_costs ADD COLUMN cost_review boolean NOT NULL DEFAULT false;
