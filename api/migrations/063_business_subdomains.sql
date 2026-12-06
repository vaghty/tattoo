-- Keep one immutable DNS namespace for legacy username aliases and custom
-- labels. Tombstones have no business FK: deleting a business cannot make an
-- address used in old links, callbacks or cookies available for reassignment.
CREATE FUNCTION vaghty_legacy_hostname_label(value text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
 SELECT value ~ '^[a-z][a-z0-9-]{1,28}[a-z0-9]$'
 AND value NOT IN ('www','api','app','admin','auth','mail','support','status','staging',
                   'assets','cdn','static','help','billing','dev','test');
$$;

CREATE FUNCTION vaghty_custom_hostname_label(value text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
 SELECT vaghty_legacy_hostname_label(value) AND value NOT LIKE 'xn--%'
 AND value NOT IN ('ns1','ns2','smtp','imap','pop','mx1','mx2','ftp','webmail',
                   'origin','dashboard','monitor','metrics');
$$;

CREATE TABLE business_hostnames (
 label text PRIMARY KEY CHECK(vaghty_legacy_hostname_label(label)),
 business_id text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(label,business_id)
);

-- Serialize the legacy snapshot with installing its write trigger.
LOCK TABLE business_usernames IN SHARE ROW EXCLUSIVE MODE;
INSERT INTO business_hostnames(label,business_id,created_at)
 SELECT username,business_id,created_at FROM business_usernames
 WHERE vaghty_legacy_hostname_label(username);

-- One live preference per business. All former settings remain permanently
-- reserved in business_hostnames and still identify the same receipt realm.
CREATE TABLE business_subdomains (
 business_id text PRIMARY KEY REFERENCES businesses(id) ON DELETE CASCADE,
 subdomain text NOT NULL CHECK(vaghty_custom_hostname_label(subdomain)),
 enabled boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 renamed_at timestamptz,
 FOREIGN KEY(subdomain,business_id) REFERENCES business_hostnames(label,business_id)
  DEFERRABLE INITIALLY DEFERRED
);

ALTER TABLE business_hostnames ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_hostnames FORCE ROW LEVEL SECURITY;
CREATE POLICY business_hostnames_exact_read ON business_hostnames FOR SELECT USING (
 current_setting('vaghty.realm',true) IN ('hostname_read','hostname_claim')
 AND label=current_setting('vaghty.hostname_label',true)
);
CREATE POLICY business_hostnames_trigger_insert ON business_hostnames FOR INSERT WITH CHECK (
 current_setting('vaghty.realm',true)='hostname_claim'
 AND label=current_setting('vaghty.hostname_label',true)
 AND business_id=current_setting('vaghty.hostname_business',true)
);
CREATE TRIGGER business_hostnames_immutable BEFORE UPDATE OR DELETE ON business_hostnames
 FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

ALTER TABLE business_subdomains ENABLE ROW LEVEL SECURITY;
ALTER TABLE business_subdomains FORCE ROW LEVEL SECURITY;
CREATE POLICY business_subdomains_provider_read ON business_subdomains FOR SELECT USING (
 current_setting('vaghty.realm',true)='provider'
 AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id
  AND b.owner_id::text=current_setting('vaghty.provider_id',true))
);
CREATE POLICY business_subdomains_provider_insert ON business_subdomains FOR INSERT WITH CHECK (
 current_setting('vaghty.realm',true)='provider'
 AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id
  AND b.owner_id::text=current_setting('vaghty.provider_id',true))
);
CREATE POLICY business_subdomains_provider_update ON business_subdomains FOR UPDATE USING (
 current_setting('vaghty.realm',true)='provider'
 AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id
  AND b.owner_id::text=current_setting('vaghty.provider_id',true))
) WITH CHECK (
 current_setting('vaghty.realm',true)='provider'
 AND EXISTS(SELECT 1 FROM businesses b WHERE b.id=business_id
  AND b.owner_id::text=current_setting('vaghty.provider_id',true))
);
CREATE POLICY business_subdomains_admin_detail_read ON business_subdomains FOR SELECT USING (
 admin_source_access(ARRAY['super_admin','support','operations','verification'])
 AND business_id=current_setting('vaghty.admin_business_id',true)
);
CREATE POLICY business_subdomains_exact_read ON business_subdomains FOR SELECT USING (
 current_setting('vaghty.realm',true)='hostname_read'
 AND business_id=current_setting('vaghty.hostname_business',true)
);
CREATE POLICY businesses_hostname_read ON businesses FOR SELECT USING (
 current_setting('vaghty.realm',true)='hostname_read'
 AND id=current_setting('vaghty.hostname_business',true)
);

-- Trigger-only writer shared by ordinary username creation/rename and custom
-- claims. It changes no legacy path records and cannot hand a label to a new
-- business. The PK is the final arbiter, not an earlier availability response.
CREATE FUNCTION vaghty_register_business_hostname() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER
SET search_path FROM CURRENT
SET vaghty.realm TO 'hostname_claim'
SET vaghty.hostname_label TO ''
SET vaghty.hostname_business TO ''
AS $$
DECLARE
 claim text;
 owner_id text;
BEGIN
 IF TG_TABLE_NAME='business_usernames' THEN
  claim:=NEW.username;
  IF NOT vaghty_legacy_hostname_label(claim) THEN RETURN NEW; END IF;
 ELSE
  claim:=NEW.subdomain;
 END IF;
 PERFORM set_config('vaghty.hostname_label',claim,true);
 PERFORM set_config('vaghty.hostname_business',NEW.business_id,true);
 INSERT INTO business_hostnames(label,business_id) VALUES(claim,NEW.business_id)
  ON CONFLICT(label) DO NOTHING;
 SELECT h.business_id INTO STRICT owner_id FROM business_hostnames h WHERE h.label=claim;
 IF owner_id<>NEW.business_id THEN
  RAISE unique_violation USING CONSTRAINT='business_hostnames_pkey',
   MESSAGE='hostname is already assigned';
 END IF;
 RETURN NEW;
END;
$$;
REVOKE EXECUTE ON FUNCTION vaghty_register_business_hostname() FROM PUBLIC;

CREATE TRIGGER business_usernames_register_hostname AFTER INSERT OR UPDATE OF username,business_id ON business_usernames
 FOR EACH ROW EXECUTE FUNCTION vaghty_register_business_hostname();
CREATE TRIGGER business_subdomains_register_hostname AFTER INSERT OR UPDATE OF subdomain ON business_subdomains
 FOR EACH ROW EXECUTE FUNCTION vaghty_register_business_hostname();

CREATE FUNCTION vaghty_hostname_owner(host_label text) RETURNS text
LANGUAGE plpgsql STABLE SECURITY INVOKER
SET search_path FROM CURRENT
SET vaghty.realm TO 'hostname_read'
SET vaghty.hostname_label TO ''
AS $$
BEGIN
 PERFORM set_config('vaghty.hostname_label',host_label,true);
 RETURN (SELECT business_id FROM business_hostnames WHERE label=host_label);
END;
$$;

CREATE FUNCTION vaghty_public_subdomain(site_business text) RETURNS text
LANGUAGE plpgsql STABLE SECURITY INVOKER
SET search_path FROM CURRENT
SET vaghty.realm TO 'hostname_read'
SET vaghty.hostname_business TO ''
AS $$
BEGIN
 PERFORM set_config('vaghty.hostname_business',site_business,true);
 IF NOT vaghty_pro_site_eligible(site_business) THEN RETURN ''; END IF;
 RETURN COALESCE((
  SELECT CASE WHEN d.business_id IS NOT NULL THEN CASE WHEN d.enabled THEN d.subdomain ELSE '' END
              WHEN vaghty_legacy_hostname_label(b.username) THEN b.username ELSE '' END
  FROM businesses b LEFT JOIN business_subdomains d ON d.business_id=b.id
  WHERE b.id=site_business
 ),'');
END;
$$;

-- An inactive/old hostname still maps to its original business for owned
-- receipt/payment recovery. Only active_label grants public intake.
CREATE FUNCTION vaghty_resolve_subdomain(host_label text)
RETURNS TABLE(business_id text, username text, active_label text, published boolean)
LANGUAGE plpgsql STABLE SECURITY INVOKER
SET search_path FROM CURRENT
SET vaghty.realm TO 'hostname_read'
SET vaghty.hostname_business TO ''
AS $$
DECLARE
 site_business text;
BEGIN
 site_business:=vaghty_hostname_owner(host_label);
 IF site_business IS NULL THEN RETURN; END IF;
 PERFORM set_config('vaghty.hostname_business',site_business,true);
 RETURN QUERY SELECT b.id,b.username,vaghty_public_subdomain(b.id),b.published
  FROM businesses b WHERE b.id=site_business;
END;
$$;

-- Install in the current schema (tests use isolated schemas) without letting
-- a caller's $user schema or a temporary table shadow the registry. This is
-- especially important for the trigger-only SECURITY DEFINER writer.
DO $$
DECLARE
 installation_schema text := current_schema();
 signature text;
BEGIN
 FOREACH signature IN ARRAY ARRAY[
  'vaghty_register_business_hostname()', 'vaghty_legacy_hostname_label(text)',
  'vaghty_custom_hostname_label(text)', 'vaghty_hostname_owner(text)',
  'vaghty_public_subdomain(text)', 'vaghty_resolve_subdomain(text)'
 ] LOOP
  EXECUTE format('ALTER FUNCTION %I.%s SET search_path TO pg_catalog,%I,pg_temp',
   installation_schema,signature,installation_schema);
 END LOOP;
END;
$$;

-- Upgrade an already provisioned restricted admin role without broadening its
-- access to hostname history, subscription facts, or write operations. Fresh
-- admin installs receive the same column grant during role provisioning.
DO $$
BEGIN
 IF to_regrole('vaghty_admin_runtime') IS NOT NULL THEN
  GRANT SELECT (business_id,subdomain,enabled) ON business_subdomains TO vaghty_admin_runtime;
 END IF;
END;
$$;
