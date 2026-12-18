-- Allow the first confirmed classification of an existing row only.
-- A future conversion needs a separate reviewed migration and data policy.
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '20s';

CREATE FUNCTION prevent_business_type_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'business type already selected' USING ERRCODE = '23514';
END;
$$;

CREATE TRIGGER businesses_preserve_type
AFTER UPDATE ON businesses
FOR EACH ROW
WHEN (OLD.business_type IS NOT NULL AND NEW.business_type IS DISTINCT FROM OLD.business_type)
EXECUTE FUNCTION prevent_business_type_change();
