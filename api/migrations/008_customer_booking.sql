ALTER TABLE appointments ADD COLUMN customer_id bigint REFERENCES customers(id);
ALTER TABLE appointments ADD COLUMN services jsonb NOT NULL DEFAULT '[]'::jsonb CHECK(jsonb_typeof(services)='array');
UPDATE appointments SET services=jsonb_build_array(jsonb_build_object('id',service_id,'name',service_name,'price_rial',price_rial::text,'duration_minutes',(extract(epoch from (ends_at-starts_at))/60)::integer,'deposit_percent',0,'archived',false));
ALTER TABLE appointments ADD COLUMN checkout jsonb;
ALTER TABLE appointments ADD COLUMN quote_key text;
ALTER TABLE appointments ADD COLUMN hold_expires_at timestamptz;
ALTER TABLE appointments ADD COLUMN payment_mode text NOT NULL DEFAULT 'manual' CHECK(payment_mode IN ('manual','mock','none'));
ALTER TABLE appointments ADD COLUMN payment_status text NOT NULL DEFAULT 'none' CHECK(payment_status IN ('none','pending','simulated_succeeded','failed'));
ALTER TABLE appointments DROP CONSTRAINT appointments_status_check;
ALTER TABLE appointments ADD CONSTRAINT appointments_status_check CHECK(status IN ('pending','held','confirmed','in_progress','completed','cancelled'));
ALTER TABLE appointments ADD CONSTRAINT appointment_hold_expiry CHECK(status<>'held' OR hold_expires_at IS NOT NULL);
ALTER TABLE appointments DROP CONSTRAINT appointments_no_overlap;
ALTER TABLE appointments ADD CONSTRAINT appointments_no_overlap EXCLUDE USING gist(business_id WITH =,tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE(status IN ('held','confirmed','in_progress','completed'));
ALTER TABLE appointments ADD CONSTRAINT customer_appointments_no_overlap EXCLUDE USING gist(customer_id WITH =,tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE(customer_id IS NOT NULL AND status IN ('held','confirmed','in_progress','completed'));
CREATE UNIQUE INDEX appointment_checkout_once ON appointments(customer_id,quote_key) WHERE quote_key IS NOT NULL;
CREATE INDEX appointment_expiring_holds ON appointments(hold_expires_at) WHERE status='held';
ALTER TABLE shop_events ALTER COLUMN actor_id DROP NOT NULL;
ALTER TABLE shop_events ADD COLUMN customer_actor_id bigint REFERENCES customers(id);
ALTER TABLE shop_events ADD CONSTRAINT shop_event_actor CHECK(num_nonnulls(actor_id,customer_actor_id)=1);
CREATE TABLE public_booking_rates (
 key bytea NOT NULL,
 window_start timestamptz NOT NULL,
 requests integer NOT NULL DEFAULT 1,
 PRIMARY KEY(key,window_start)
);
