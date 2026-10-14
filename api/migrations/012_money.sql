-- All balances are integer Rial. Historical mock/manual payments create no money.
ALTER TABLE appointments DROP CONSTRAINT appointments_payment_mode_check;
ALTER TABLE appointments ADD CONSTRAINT appointments_payment_mode_check CHECK(payment_mode IN ('manual','mock','none','wallet'));
ALTER TABLE appointments DROP CONSTRAINT appointments_payment_status_check;
ALTER TABLE appointments ADD CONSTRAINT appointments_payment_status_check CHECK(payment_status IN ('none','pending','simulated_succeeded','failed','paid','refunded'));
ALTER TABLE appointments ADD COLUMN online_rial bigint NOT NULL DEFAULT 0 CHECK(online_rial>=0);
ALTER TABLE appointments ADD COLUMN offline_rial bigint NOT NULL DEFAULT 0 CHECK(offline_rial>=0);
ALTER TABLE appointments ADD COLUMN settlement_requested boolean NOT NULL DEFAULT false;
CREATE TABLE money_accounts (
 id text PRIMARY KEY,
 balance bigint NOT NULL DEFAULT 0,
 allow_negative boolean NOT NULL DEFAULT false,
 CHECK(balance>=0 OR allow_negative)
);
INSERT INTO money_accounts(id,allow_negative) VALUES('system:clearing',true),('system:sms',false),('system:expenses',true);
CREATE TABLE money_transfers (
 id text PRIMARY KEY,
 debit text NOT NULL REFERENCES money_accounts(id),
 credit text NOT NULL REFERENCES money_accounts(id),
 amount bigint NOT NULL CHECK(amount>0 AND amount%10=0),
 kind text NOT NULL,
 reference text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(debit<>credit)
);
CREATE INDEX money_transfers_debit ON money_transfers(debit,created_at DESC,id);
CREATE INDEX money_transfers_credit ON money_transfers(credit,created_at DESC,id);
CREATE FUNCTION money_post() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM id FROM money_accounts WHERE id IN (NEW.debit,NEW.credit) ORDER BY id FOR UPDATE;
 UPDATE money_accounts SET balance=balance-NEW.amount WHERE id=NEW.debit;
 UPDATE money_accounts SET balance=balance+NEW.amount WHERE id=NEW.credit;
 RETURN NEW;
END $$;
CREATE TRIGGER money_post AFTER INSERT ON money_transfers FOR EACH ROW EXECUTE FUNCTION money_post();
CREATE FUNCTION money_immutable() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'journal is immutable'; END $$;
CREATE TRIGGER money_immutable BEFORE UPDATE OR DELETE ON money_transfers FOR EACH ROW EXECUTE FUNCTION money_immutable();
CREATE TABLE money_payments (
 id text PRIMARY KEY,
 realm text NOT NULL CHECK(realm IN ('customer','provider')),
 actor_id bigint NOT NULL,
 purpose text NOT NULL CHECK(purpose IN ('topup','booking','settlement','sms')),
 booking_id text REFERENCES appointments(id),
 amount bigint NOT NULL CHECK(amount>=1000 AND amount<=10000000000 AND amount%10=0),
 quantity integer NOT NULL DEFAULT 0 CHECK(quantity>=0 AND quantity<=1000000),
 token text UNIQUE,
 external_id text UNIQUE,
 state text NOT NULL DEFAULT 'created' CHECK(state IN ('created','requesting','ready','verifying','paid','failed','review')),
 error_code text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX money_payments_owner ON money_payments(realm,actor_id,created_at DESC);
CREATE INDEX money_payments_pending ON money_payments(updated_at) WHERE state NOT IN ('paid','failed');
CREATE TABLE money_lots (
 payment_id text PRIMARY KEY REFERENCES money_payments(id),
 customer_id bigint NOT NULL REFERENCES customers(id),
 amount bigint NOT NULL CHECK(amount>0),
 available bigint NOT NULL CHECK(available>=0 AND available<=amount),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX money_lots_customer ON money_lots(customer_id,created_at,payment_id);
CREATE TABLE money_booking_lots (
 booking_id text NOT NULL REFERENCES appointments(id),
 payment_id text NOT NULL REFERENCES money_lots(payment_id),
 amount bigint NOT NULL CHECK(amount>0),
 returned boolean NOT NULL DEFAULT false,
 PRIMARY KEY(booking_id,payment_id)
);
CREATE TABLE money_kyc (
 provider_id bigint PRIMARY KEY REFERENCES providers(id),
 version bigint NOT NULL DEFAULT 1,
 protected_data bytea NOT NULL,
 iban_last4 text NOT NULL,
 state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','verified','rejected','review')),
 error_code text NOT NULL DEFAULT '',
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE money_outgoing (
 id text PRIMARY KEY,
 realm text NOT NULL CHECK(realm IN ('customer','provider')),
 actor_id bigint NOT NULL,
 kind text NOT NULL CHECK(kind IN ('refund','payout')),
 payment_id text REFERENCES money_payments(id),
 amount bigint NOT NULL CHECK(amount>0 AND amount%10=0),
 protected_destination bytea,
 state text NOT NULL DEFAULT 'created' CHECK(state IN ('created','submitting','pending','settled','failed','review')),
 external_id text,
 error_code text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX money_outgoing_owner ON money_outgoing(realm,actor_id,created_at DESC);
-- Every cancellation path (including hold expiry and unpublication) releases funds.
CREATE FUNCTION money_booking_transition() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE held bigint; owner bigint;
BEGIN
 IF NEW.status=OLD.status THEN RETURN NEW; END IF;
 IF NEW.status NOT IN ('cancelled','pending','completed') THEN RETURN NEW; END IF;
 SELECT balance INTO held FROM money_accounts WHERE id='booking:'||NEW.id FOR UPDATE;
 IF COALESCE(held,0)=0 THEN RETURN NEW; END IF;
 IF NEW.status='completed' THEN
  SELECT owner_id INTO owner FROM businesses WHERE id=NEW.business_id;
  INSERT INTO money_accounts(id) VALUES('provider:'||owner) ON CONFLICT DO NOTHING;
  INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES('complete:'||NEW.id,'booking:'||NEW.id,'provider:'||owner,held,'service.completed',NEW.id);
 ELSE
  INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) VALUES('release:'||NEW.id,'booking:'||NEW.id,'customer:'||NEW.customer_id,held,'booking.released',NEW.id);
  UPDATE money_lots l SET available=l.available+b.amount FROM money_booking_lots b WHERE b.booking_id=NEW.id AND b.payment_id=l.payment_id AND NOT b.returned;
  UPDATE money_booking_lots SET returned=true WHERE booking_id=NEW.id;
  NEW.online_rial:=0;
  NEW.payment_status:='refunded';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER money_booking_transition BEFORE UPDATE OF status ON appointments FOR EACH ROW EXECUTE FUNCTION money_booking_transition();
CREATE TABLE sms_balances (
 provider_id bigint PRIMARY KEY REFERENCES providers(id),
 available bigint NOT NULL DEFAULT 0 CHECK(available>=0),
 reserved bigint NOT NULL DEFAULT 0 CHECK(reserved>=0)
);
CREATE TABLE sms_credit_entries (
 id text PRIMARY KEY,
 provider_id bigint NOT NULL REFERENCES providers(id),
 available_delta bigint NOT NULL,
 reserved_delta bigint NOT NULL,
 kind text NOT NULL,
 reference text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE FUNCTION sms_credit_post() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO sms_balances(provider_id) VALUES(NEW.provider_id) ON CONFLICT DO NOTHING;
 UPDATE sms_balances SET available=available+NEW.available_delta,reserved=reserved+NEW.reserved_delta WHERE provider_id=NEW.provider_id;
 RETURN NEW;
END $$;
CREATE TRIGGER sms_credit_post AFTER INSERT ON sms_credit_entries FOR EACH ROW EXECUTE FUNCTION sms_credit_post();
CREATE TRIGGER sms_credit_immutable BEFORE UPDATE OR DELETE ON sms_credit_entries FOR EACH ROW EXECUTE FUNCTION money_immutable();
