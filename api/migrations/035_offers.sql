-- Additive promotion domain. Historical appointment prices are not rewritten.
CREATE TABLE offers (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 name text NOT NULL CHECK(length(name) BETWEEN 1 AND 100),
 category text NOT NULL,
 template_id text NOT NULL DEFAULT '',
 status text NOT NULL CHECK(status IN ('draft','active','paused','archived')),
 definition jsonb NOT NULL CHECK(jsonb_typeof(definition)='object'),
 starts_at timestamptz,
 expires_at timestamptz,
 public_visible boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(expires_at IS NULL OR starts_at IS NULL OR expires_at>starts_at),
 UNIQUE(business_id,id)
);
CREATE INDEX offers_discovery ON offers(business_id,status,starts_at,expires_at);
CREATE INDEX offers_public ON offers(business_id,expires_at) WHERE public_visible AND status='active';
CREATE TABLE offer_services (
 business_id text NOT NULL,
 offer_id text NOT NULL,
 service_id text NOT NULL,
 excluded boolean NOT NULL DEFAULT false,
 PRIMARY KEY(offer_id,service_id),
 FOREIGN KEY(business_id,offer_id) REFERENCES offers(business_id,id)
);
CREATE TABLE offer_segments (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 name text NOT NULL CHECK(length(name) BETWEEN 1 AND 100),
 version bigint NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(business_id,id)
);
CREATE TABLE offer_segment_members (
 business_id text NOT NULL,
 segment_id text NOT NULL,
 client_id text NOT NULL,
 PRIMARY KEY(segment_id,client_id),
 FOREIGN KEY(business_id,segment_id) REFERENCES offer_segments(business_id,id),
 FOREIGN KEY(business_id,client_id) REFERENCES shop_clients(business_id,id)
);
CREATE TABLE offer_assignments (
 id text PRIMARY KEY,
 business_id text NOT NULL,
 offer_id text NOT NULL,
 client_id text NOT NULL,
 issuance_key text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('personal','reward','automatic')),
 available_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz,
 revoked_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(offer_id,client_id,issuance_key),
 UNIQUE(business_id,id),
 FOREIGN KEY(business_id,offer_id) REFERENCES offers(business_id,id),
 FOREIGN KEY(business_id,client_id) REFERENCES shop_clients(business_id,id),
 CHECK(expires_at IS NULL OR expires_at>available_at)
);
CREATE INDEX offer_assignments_customer ON offer_assignments(business_id,client_id,offer_id);
CREATE TABLE offer_redemptions (
 id text PRIMARY KEY,
 business_id text NOT NULL,
 offer_id text NOT NULL,
 client_id text NOT NULL,
 booking_id text NOT NULL UNIQUE REFERENCES appointments(id),
 assignment_id text,
 state text NOT NULL CHECK(state IN ('reserved','redeemed','completed','released','cancelled')),
 discount_rial bigint NOT NULL CHECK(discount_rial>0 AND discount_rial%10=0),
 gross_rial bigint NOT NULL CHECK(gross_rial>=discount_rial),
 snapshot jsonb NOT NULL,
 new_customer boolean NOT NULL DEFAULT false,
 reactivated boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(business_id,offer_id) REFERENCES offers(business_id,id),
 FOREIGN KEY(business_id,client_id) REFERENCES shop_clients(business_id,id),
 FOREIGN KEY(business_id,assignment_id) REFERENCES offer_assignments(business_id,id)
);
CREATE INDEX offer_redemptions_usage ON offer_redemptions(offer_id,client_id,state);
CREATE UNIQUE INDEX offer_reward_once ON offer_redemptions(assignment_id) WHERE assignment_id IS NOT NULL AND state IN ('reserved','redeemed','completed','cancelled');
CREATE TABLE offer_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 offer_id text REFERENCES offers(id),
 kind text NOT NULL,
 resource_id text NOT NULL,
 actor text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX offer_events_campaign ON offer_events(business_id,offer_id,id DESC);
CREATE TRIGGER offer_events_immutable BEFORE UPDATE OR DELETE ON offer_events FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE FUNCTION offer_redemption_history() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'offer history is immutable'; END IF;
 IF (NEW.id,NEW.business_id,NEW.offer_id,NEW.client_id,NEW.booking_id,NEW.assignment_id,NEW.discount_rial,NEW.gross_rial,NEW.snapshot,NEW.new_customer,NEW.reactivated,NEW.created_at)
 IS DISTINCT FROM (OLD.id,OLD.business_id,OLD.offer_id,OLD.client_id,OLD.booking_id,OLD.assignment_id,OLD.discount_rial,OLD.gross_rial,OLD.snapshot,OLD.new_customer,OLD.reactivated,OLD.created_at)
 THEN RAISE EXCEPTION 'offer snapshot is immutable'; END IF;
 IF NEW.state<>OLD.state AND NOT (
   (OLD.state='reserved' AND NEW.state IN ('redeemed','released')) OR
   (OLD.state='redeemed' AND NEW.state IN ('completed','released','cancelled'))
 ) THEN RAISE EXCEPTION 'invalid offer transition'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER offer_redemption_history BEFORE UPDATE OR DELETE ON offer_redemptions FOR EACH ROW EXECUTE FUNCTION offer_redemption_history();
-- Covers every cancellation path, including expiry, unpublication and money.
CREATE FUNCTION offer_booking_transition() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r offer_redemptions; next_state text;
BEGIN
 IF NEW.status=OLD.status THEN RETURN NEW; END IF;
 SELECT * INTO r FROM offer_redemptions WHERE booking_id=NEW.id FOR UPDATE;
 IF NOT FOUND THEN RETURN NEW; END IF;
 IF NEW.status='confirmed' AND r.state='reserved' THEN next_state:='redeemed';
 ELSIF NEW.status='completed' AND r.state='redeemed' THEN next_state:='completed';
 ELSIF NEW.status IN ('cancelled','pending') AND r.state IN ('reserved','redeemed') THEN
  next_state:=CASE WHEN r.state='reserved' OR COALESCE(r.snapshot->'definition'->>'cancellation_policy','restore')='restore' THEN 'released' ELSE 'cancelled' END;
 ELSE RETURN NEW; END IF;
 UPDATE offer_redemptions SET state=next_state,updated_at=clock_timestamp() WHERE id=r.id;
 INSERT INTO offer_events(business_id,offer_id,kind,resource_id,actor) VALUES(r.business_id,r.offer_id,'redemption.'||next_state,r.id,COALESCE(current_setting('barbers.actor',true),'system'));
 RETURN NEW;
END $$;
CREATE TRIGGER offer_booking_transition AFTER UPDATE OF status ON appointments FOR EACH ROW EXECUTE FUNCTION offer_booking_transition();
CREATE TABLE offer_customer_preferences (
 customer_id bigint PRIMARY KEY REFERENCES customers(id),
 birthday date,
 notifications boolean NOT NULL DEFAULT true,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(birthday IS NULL OR birthday BETWEEN DATE '1900-01-01' AND DATE '2100-01-01')
);
-- Durable in-app delivery. Marketing SMS continues through the consent/credit
-- protected campaign system; an appointment reminder is never used for marketing.
CREATE TABLE offer_notifications (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 business_id text NOT NULL,
 assignment_id text NOT NULL,
 client_id text NOT NULL,
 kind text NOT NULL,
 read_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(assignment_id,kind),
 FOREIGN KEY(business_id,assignment_id) REFERENCES offer_assignments(business_id,id),
 FOREIGN KEY(business_id,client_id) REFERENCES shop_clients(business_id,id)
);
CREATE INDEX offer_notifications_client ON offer_notifications(business_id,client_id,id DESC);
CREATE TABLE offer_template_settings (
 template_id text PRIMARY KEY,
 enabled boolean NOT NULL DEFAULT true,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE offer_controls (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 enabled boolean NOT NULL DEFAULT true,
 fixed_enabled boolean NOT NULL DEFAULT true,
 max_percentage integer NOT NULL DEFAULT 100 CHECK(max_percentage BETWEEN 1 AND 100),
 default_customer_limit integer NOT NULL DEFAULT 1 CHECK(default_customer_limit>0),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
INSERT INTO offer_controls(singleton) VALUES(true);
