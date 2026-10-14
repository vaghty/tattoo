-- External banking fees may be a whole Rial rather than a whole Toman.
ALTER TABLE money_transfers DROP CONSTRAINT money_transfers_amount_check;
ALTER TABLE money_transfers ADD CONSTRAINT money_transfers_amount_check CHECK(amount>0);
CREATE INDEX money_outgoing_pending ON money_outgoing(updated_at,id) WHERE state IN ('created','submitting','pending','review');
