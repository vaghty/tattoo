-- A request/offer does not occupy a slot. Only acceptance creates an appointment
-- through the existing capacity/ledger boundary. Older receipts remain independent.
CREATE TABLE booking_requests (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 customer_id bigint NOT NULL REFERENCES customers(id),
 requested_quote jsonb NOT NULL,
 note_cipher bytea,
 state text NOT NULL DEFAULT 'requested' CHECK(state IN ('requested','offered','accepted','payment_pending','payment_failed_retryable','confirmed','declined','cancelled','expired')),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 revision bigint NOT NULL DEFAULT 0 CHECK(revision>=0),
 booking_id text UNIQUE REFERENCES appointments(id),
 expires_at timestamptz NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX booking_requests_customer ON booking_requests(customer_id,created_at DESC,id DESC);
CREATE INDEX booking_requests_business ON booking_requests(business_id,created_at DESC,id DESC);
CREATE INDEX booking_requests_outstanding ON booking_requests(customer_id,expires_at) WHERE state IN ('requested','offered');
CREATE TABLE booking_request_proposals (
 request_id text NOT NULL REFERENCES booking_requests(id),
 revision bigint NOT NULL CHECK(revision>0),
 quote jsonb NOT NULL,
 expires_at timestamptz NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(request_id,revision)
);
CREATE TABLE booking_request_history (
 request_id text NOT NULL REFERENCES booking_requests(id),
 version bigint NOT NULL,
 state text NOT NULL,
 revision bigint NOT NULL,
 actor text NOT NULL CHECK(actor IN ('customer','provider','platform')),
 booking_id text REFERENCES appointments(id),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(request_id,version)
);
CREATE INDEX booking_request_history_attempt ON booking_request_history(booking_id) WHERE booking_id IS NOT NULL;
CREATE FUNCTION booking_request_history_add() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE who text; kind text; recipient bigint; title text; dest text;
BEGIN
 IF TG_OP='UPDATE' AND NEW.version=OLD.version THEN RETURN NEW; END IF;
 who:=COALESCE(NULLIF(current_setting('barbers.actor',true),''),'platform');
 IF who NOT IN ('customer','provider') THEN who:='platform'; END IF;
 INSERT INTO booking_request_history(request_id,version,state,revision,actor,booking_id)
 VALUES(NEW.id,NEW.version,NEW.state,NEW.revision,who,NEW.booking_id);
 IF NEW.state='payment_failed_retryable' THEN
  INSERT INTO jobs(kind,dedupe_key,payload,available_at)
  VALUES('booking.request_expire','booking:request:'||NEW.id||':'||NEW.version,
     jsonb_build_object('id',NEW.id,'version',NEW.version),NEW.expires_at)
  ON CONFLICT(dedupe_key) DO NOTHING;
 END IF;
 kind:='booking_request.'||NEW.state;
 dest:='/booking/?request='||NEW.id;
 IF NEW.state='requested' OR (who='customer' AND NEW.state IN ('cancelled','declined')) THEN
  SELECT owner_id INTO recipient FROM businesses WHERE id=NEW.business_id;
  title:=CASE NEW.state WHEN 'requested' THEN 'درخواست نوبت تازه' WHEN 'cancelled' THEN 'درخواست نوبت لغو شد' ELSE 'مشتری پیشنهاد نوبت را رد کرد' END;
  INSERT INTO provider_notifications(provider_id,kind,title,body,href,event_key)
  VALUES(recipient,kind,title,'درخواست را در تقویم ببینید.','/provider/calendar/?request='||NEW.id,NEW.id||':'||NEW.version);
 END IF;
 IF NEW.state IN ('offered','payment_failed_retryable','expired') OR (who='provider' AND NEW.state='declined') THEN
  title:=CASE NEW.state WHEN 'offered' THEN 'پیشنهاد نوبت آماده است' WHEN 'payment_failed_retryable' THEN 'پرداخت نوبت کامل نشد' WHEN 'expired' THEN 'مهلت نوبت تمام شد' ELSE 'کسب‌وکار درخواست نوبت را رد کرد' END;
  INSERT INTO customer_notifications(customer_id,kind,title,body,href,event_key)
  VALUES(NEW.customer_id,kind,title,'برای دیدن وضعیت، درخواست نوبت را باز کن.',dest,NEW.id||':'||NEW.version);
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER booking_request_history_add AFTER INSERT OR UPDATE ON booking_requests FOR EACH ROW EXECUTE FUNCTION booking_request_history_add();

-- The ordinary finance and expiry workers own the accepted appointment.
-- Their durable outcome advances only the current linked request attempt.
CREATE FUNCTION booking_request_finish_appointment() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE next text;
BEGIN
 IF NEW.status=OLD.status THEN RETURN NEW; END IF;
 IF NEW.status='confirmed' AND OLD.status='held' THEN next:='confirmed';
 ELSIF NEW.status='pending' AND OLD.status='held' THEN next:='payment_failed_retryable';
 ELSIF NEW.status='cancelled' AND OLD.status='held' THEN
  next:=CASE WHEN OLD.hold_expires_at<=clock_timestamp() THEN 'expired' ELSE 'cancelled' END;
 ELSIF NEW.status='cancelled' AND OLD.status IN ('confirmed','in_progress') THEN next:='cancelled';
 ELSE RETURN NEW; END IF;
 UPDATE booking_requests SET state=next,version=version+1
 WHERE booking_id=NEW.id AND state IN ('accepted','payment_pending','confirmed');
 RETURN NEW;
END $$;
CREATE TRIGGER booking_request_finish_appointment AFTER UPDATE OF status ON appointments FOR EACH ROW EXECUTE FUNCTION booking_request_finish_appointment();
