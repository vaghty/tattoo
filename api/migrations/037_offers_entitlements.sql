-- Preserve the already-applied 035 bytes. Extend entitlement and consent data.
ALTER TABLE offer_redemptions ADD COLUMN single_entitlement boolean NOT NULL DEFAULT false;
UPDATE offer_redemptions SET single_entitlement=true
 WHERE COALESCE(snapshot->'definition'->'reward'->>'kind','none')<>'none';
DROP INDEX offer_reward_once;
CREATE UNIQUE INDEX offer_reward_once ON offer_redemptions(assignment_id)
 WHERE assignment_id IS NOT NULL AND single_entitlement AND state IN ('reserved','redeemed','completed','cancelled');
CREATE OR REPLACE FUNCTION offer_redemption_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'offer history is immutable'; END IF;
 IF (NEW.id,NEW.business_id,NEW.offer_id,NEW.client_id,NEW.booking_id,NEW.assignment_id,NEW.discount_rial,NEW.gross_rial,NEW.snapshot,NEW.new_customer,NEW.reactivated,NEW.single_entitlement,NEW.created_at)
 IS DISTINCT FROM (OLD.id,OLD.business_id,OLD.offer_id,OLD.client_id,OLD.booking_id,OLD.assignment_id,OLD.discount_rial,OLD.gross_rial,OLD.snapshot,OLD.new_customer,OLD.reactivated,OLD.single_entitlement,OLD.created_at)
 THEN RAISE EXCEPTION 'offer snapshot is immutable'; END IF;
 IF NEW.state<>OLD.state AND NOT (
   (OLD.state='reserved' AND NEW.state IN ('redeemed','released')) OR
   (OLD.state='redeemed' AND NEW.state IN ('completed','released','cancelled'))
 ) THEN RAISE EXCEPTION 'invalid offer transition'; END IF;
 RETURN NEW;
END $$;
ALTER TABLE offer_customer_preferences ADD COLUMN contact_key bytea UNIQUE;
ALTER TABLE offer_customer_preferences ADD COLUMN measurements boolean NOT NULL DEFAULT false;
ALTER TABLE offer_customer_preferences ADD COLUMN birthday_month smallint CHECK(birthday_month BETWEEN 1 AND 12);
CREATE TABLE offer_impressions (
 business_id text NOT NULL,
 offer_id text NOT NULL,
 customer_id bigint NOT NULL REFERENCES customers(id),
 day date NOT NULL DEFAULT (clock_timestamp() AT TIME ZONE 'Asia/Tehran')::date,
 PRIMARY KEY(offer_id,customer_id,day),
 FOREIGN KEY(business_id,offer_id) REFERENCES offers(business_id,id)
);
