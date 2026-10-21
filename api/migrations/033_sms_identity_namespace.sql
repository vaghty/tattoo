-- Separate database installations sharing a vendor account must not start their
-- local IDs at 1. A durable random namespace gives each installation a disjoint
-- 2^32-ID range. Never run a restored clone alongside its original installation.
CREATE TABLE sms_installation (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 namespace bigint NOT NULL CHECK(namespace BETWEEN 1 AND 1073741824),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER sms_installation_immutable BEFORE UPDATE OR DELETE ON sms_installation FOR EACH ROW EXECUTE FUNCTION money_immutable();
DO $$
DECLARE ns bigint; base bigint; seq text;
BEGIN
 LOOP
  ns:=(('x'||substr(replace(gen_random_uuid()::text,'-',''),1,8))::bit(32)::bigint & 1073741823)+1;
  base:=ns*4294967296;
  EXIT WHEN NOT EXISTS(SELECT 1 FROM sms_recipients WHERE id BETWEEN base AND base+4294967295)
   AND NOT EXISTS(SELECT 1 FROM sms_notices WHERE id BETWEEN base AND base+4294967295);
 END LOOP;
 INSERT INTO sms_installation(singleton,namespace) VALUES(true,ns);
 seq:=pg_get_serial_sequence('sms_recipients','id');
 EXECUTE format('ALTER SEQUENCE %s START WITH %s MINVALUE %s MAXVALUE %s RESTART WITH %s',seq,base+1,base+1,base+4294967295,base+1);
END $$;
