-- Bound the provider's frequent live revision and receipt-window reads.
CREATE INDEX shop_events_business_revision ON shop_events(business_id,id DESC);
CREATE INDEX appointments_receipt_day ON appointments(business_id,completed_at) WHERE status='completed';
