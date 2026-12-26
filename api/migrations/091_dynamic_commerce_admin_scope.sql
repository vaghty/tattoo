-- Reserved subscription-commerce scope, separate from historical financial
-- records and the independently controlled dynamic admission switch. No SQL
-- GRANT is issued; runtime role grants/capability verification remain separate.
DO $$
DECLARE name text; matches integer;
BEGIN
 SELECT count(*),min(conname) INTO matches,name FROM pg_constraint
 WHERE conrelid='subscription_commercial_offers'::regclass AND contype='c'
 AND pg_get_constraintdef(oid) LIKE '%state%' AND pg_get_constraintdef(oid) LIKE '%current_revision%';
 IF matches<>1 THEN RAISE EXCEPTION 'expected one commercial offer publication pointer check'; END IF;
 EXECUTE format('ALTER TABLE subscription_commercial_offers DROP CONSTRAINT %I',name);
END $$;
-- Newly created drafts can be archived without creating an unwanted public
-- revision. A published active/inactive logical offer still requires a pointer.
ALTER TABLE subscription_commercial_offers ADD CONSTRAINT subscription_commercial_offer_state_pointer CHECK(state IN ('draft','archived') OR current_revision IS NOT NULL);

CREATE POLICY commercial_admin_create_offer ON subscription_commercial_offers FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']) AND plan='pro' AND state='draft' AND current_revision IS NULL);
CREATE POLICY commercial_admin_change_offer ON subscription_commercial_offers FOR UPDATE USING(admin_source_access(ARRAY['super_admin']) AND plan='pro') WITH CHECK(admin_source_access(ARRAY['super_admin']) AND plan='pro');
CREATE POLICY commercial_admin_create_revision ON subscription_commercial_revisions FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']) AND plan='pro');
CREATE POLICY commercial_admin_publish_revision ON subscription_commercial_publications FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']) AND plan='pro' AND epoch='dynamic-pro-v1');
-- Immutable existing priced variants may only be appended to the new epoch;
-- historical catalogue rows, controls and payment evidence are not writable.
CREATE POLICY commercial_admin_add_dynamic_variant ON subscription_offers FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']) AND catalogue_version='dynamic-pro-v1' AND plan='pro');
CREATE POLICY commercial_admin_create_promotion ON subscription_commercial_promotions FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']));
CREATE POLICY commercial_admin_create_promotion_revision ON subscription_commercial_promotion_revisions FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']) AND plan='pro');
CREATE POLICY commercial_admin_publish_promotion ON subscription_commercial_promotion_publications FOR INSERT WITH CHECK(admin_source_access(ARRAY['super_admin']) AND plan='pro' AND epoch='dynamic-pro-v1' AND state='published');
CREATE POLICY commercial_admin_terminate_promotion ON subscription_commercial_promotion_publications FOR UPDATE USING(admin_source_access(ARRAY['super_admin']) AND state='published') WITH CHECK(admin_source_access(ARRAY['super_admin']) AND state='terminated');
