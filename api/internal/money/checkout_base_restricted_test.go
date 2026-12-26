package money

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
)

// Disposable prototype only. No migration, service route, production grants,
// gateway, worker job or real payment. The fixed SECURITY DEFINER capability
// is limited to unaffiliated dynamic monthly base purchases; all other offers
// and any currently published promo are refused.
const syntheticBaseCheckout = `
CREATE FUNCTION prototype_base_checkout(p_session text,p_access bytea,p_key text,p_offer text,p_variant text,p_price bigint)
RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT AS $$
DECLARE buyer bigint; business text; seq bigint; variant text; price bigint; months integer; policy text; open_gate boolean;
 request_hash bytea; old_hash bytea; old_state text; old_status integer; old_response jsonb; receipt jsonb;
 own_order text; own_payment text; order_count bigint; payment_count bigint; snap jsonb; new_order text; new_payment text; n timestamptz;
BEGIN
 IF current_setting('transaction_isolation')<>'read committed' OR octet_length(p_access) IS DISTINCT FROM 32
 OR p_key IS NULL OR p_key COLLATE "C" !~ '^[A-Za-z0-9_-]{8,128}$'
 OR p_offer IS NULL OR p_offer COLLATE "C" !~ '^[a-z0-9][a-z0-9_-]{0,63}$'
 OR p_variant IS NULL OR p_variant COLLATE "C" !~ '^[a-z0-9][a-z0-9_-]{0,127}$'
 OR p_price IS NULL OR p_price<1000 OR p_price>10000000000 OR p_price%10<>0
 THEN RAISE EXCEPTION 'prototype invalid request' USING ERRCODE='22023'; END IF;
 SELECT a.provider_id INTO buyer FROM auth_sessions a WHERE a.id=p_session AND a.realm='provider' AND a.customer_id IS NULL AND a.access_hash=p_access FOR UPDATE;
 IF buyer IS NULL OR NOT EXISTS(SELECT 1 FROM auth_sessions a WHERE a.id=p_session AND a.provider_id=buyer AND a.realm='provider' AND a.access_hash=p_access AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.access_expires_at>clock_timestamp())
 THEN RAISE EXCEPTION 'prototype session unavailable' USING ERRCODE='28000'; END IF;
 IF p_offer<>'pro-monthly' THEN RAISE EXCEPTION 'prototype unsupported' USING ERRCODE='23514'; END IF;
 PERFORM set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',buyer::text,true);
 request_hash:=sha256(convert_to('{"offer_id":'||to_json(p_offer)::text||',"offer_revision":'||to_json(p_variant)::text||',"expected_price_rial":'||to_json(p_price::text)::text||'}','UTF8'));
 IF NOT pg_try_advisory_xact_lock(hashtextextended('"provider"/'||to_json(buyer::text)::text||'/"subscription.purchase"/'||to_json(p_key)::text,0))
 THEN RAISE EXCEPTION 'prototype command busy' USING ERRCODE='40001'; END IF;
 SELECT c.request_hash,c.state,c.status_code,c.response INTO old_hash,old_state,old_status,old_response FROM command_results c
 WHERE c.realm='provider' AND c.actor_id=buyer::text AND c.operation='subscription.purchase' AND c.logical_key=p_key;
 IF FOUND THEN
  IF old_hash IS DISTINCT FROM request_hash OR old_state<>'complete' OR old_status<>200 OR old_response IS NULL OR old_response IS DISTINCT FROM jsonb_build_object('order_id',old_response->>'order_id','payment_id',old_response->>'payment_id')
  OR jsonb_typeof(old_response->'order_id') IS DISTINCT FROM 'string' OR jsonb_typeof(old_response->'payment_id') IS DISTINCT FROM 'string'
  THEN RAISE EXCEPTION 'prototype receipt conflict' USING ERRCODE='23514'; END IF;
  IF NOT EXISTS(SELECT 1 FROM subscription_orders o JOIN money_payments p ON p.id=o.payment_id AND p.actor_id=buyer AND p.realm='provider' AND p.purpose='subscription' AND p.amount=o.price_rial AND p.booking_id IS NULL AND p.quantity=0
   JOIN subscription_commercial_orders x ON x.order_id=o.id AND x.offer_id=p_offer AND x.variant_id=p_variant AND x.payable_rial=p_price AND x.promotion_id IS NULL
   WHERE o.id=old_response->>'order_id' AND p.id=old_response->>'payment_id' AND o.provider_id=buyer AND o.catalogue_version='dynamic-pro-v1' AND o.offer_id=p_variant AND o.price_rial=p_price)
  THEN RAISE EXCEPTION 'prototype receipt evidence missing' USING ERRCODE='23514'; END IF;
  IF NOT EXISTS(SELECT 1 FROM auth_sessions a WHERE a.id=p_session AND a.provider_id=buyer AND a.access_hash=p_access AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.access_expires_at>clock_timestamp()) THEN RAISE EXCEPTION 'prototype session unavailable' USING ERRCODE='28000'; END IF;
  RETURN old_response;
 END IF;
 INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state) VALUES('provider',buyer::text,'subscription.purchase',p_key,request_hash,'in_flight');
 PERFORM pg_advisory_xact_lock(hashtextextended('shop:'||buyer::text,0));
 PERFORM 1 FROM providers p WHERE p.id=buyer AND p.account_kind='business' FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'prototype no business' USING ERRCODE='23514'; END IF;
 SELECT b.id INTO business FROM businesses b WHERE b.owner_id=buyer FOR UPDATE;
 IF business IS NULL THEN RAISE EXCEPTION 'prototype no business' USING ERRCODE='23514'; END IF;
 SELECT c.policy_version INTO policy FROM subscription_controls c WHERE singleton AND c.sales_enabled AND c.active_catalogue_version='dynamic-pro-v1' FOR SHARE;
 SELECT a.enabled INTO open_gate FROM subscription_dynamic_admission a WHERE singleton FOR SHARE;
 IF open_gate IS DISTINCT FROM true OR policy IS DISTINCT FROM 'pro-commerce-2026-12-03-v1' THEN RAISE EXCEPTION 'prototype gate closed' USING ERRCODE='23514'; END IF;
 SELECT count(*) INTO order_count FROM subscription_orders o WHERE o.provider_id=buyer AND o.state IN ('awaiting_payment','review');
 IF order_count>0 THEN
  SELECT o.id,o.payment_id INTO own_order,own_payment FROM subscription_orders o JOIN subscription_commercial_orders x ON x.order_id=o.id
   JOIN money_payments p ON p.id=o.payment_id AND p.realm='provider' AND p.actor_id=buyer AND p.purpose='subscription' AND p.amount=o.price_rial AND p.booking_id IS NULL AND p.quantity=0 AND p.state IN ('created','requesting','ready','verifying','review')
   WHERE o.provider_id=buyer AND o.business_id=business AND o.catalogue_version='dynamic-pro-v1' AND o.offer_id=p_variant AND o.price_rial=p_price
   AND o.state IN ('awaiting_payment','review') AND x.offer_id=p_offer AND x.variant_id=p_variant AND x.payable_rial=p_price AND x.promotion_id IS NULL
   AND NOT EXISTS(SELECT 1 FROM subscription_checkout_attribution a WHERE a.order_id=o.id);
  IF order_count<>1 OR own_order IS NULL OR own_payment IS NULL THEN RAISE EXCEPTION 'prototype pending conflict' USING ERRCODE='23514'; END IF;
  receipt:=jsonb_build_object('order_id',own_order,'payment_id',own_payment);
 ELSE
  PERFORM 1 FROM subscription_commercial_offers o WHERE o.id=p_offer AND o.plan='pro' AND o.state='active' FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'prototype offer unavailable' USING ERRCODE='23514'; END IF;
  n:=clock_timestamp();
  SELECT CASE WHEN o.scheduled_starts_at<=n THEN o.scheduled_revision ELSE o.current_revision END INTO seq FROM subscription_commercial_offers o WHERE o.id=p_offer AND o.state='active';
  SELECT r.paid_months,r.base_price_rial,p.variant_id INTO months,price,variant
   FROM subscription_commercial_revisions r JOIN subscription_commercial_publications p ON p.offer_id=r.offer_id AND p.revision=r.revision
   WHERE r.offer_id=p_offer AND r.revision=seq AND r.starts_at<=n AND (r.ends_at IS NULL OR n<r.ends_at);
  IF seq IS NULL OR months IS DISTINCT FROM 1 OR price IS DISTINCT FROM p_price OR variant IS DISTINCT FROM p_variant
    OR EXISTS(SELECT 1 FROM subscription_commercial_promotion_publications p WHERE p.offer_id=p_offer AND p.offer_revision=seq AND p.state='published' AND p.starts_at<=n AND n<p.ends_at)
  THEN RAISE EXCEPTION 'prototype stale or promotional offer' USING ERRCODE='23514'; END IF;
  SELECT count(*) INTO payment_count FROM money_payments p WHERE p.realm='provider' AND p.actor_id=buyer AND p.created_at>clock_timestamp()-interval '1 hour';
  IF payment_count>=20 THEN RAISE EXCEPTION 'prototype payment rate' USING ERRCODE='23514'; END IF;
  IF NOT EXISTS(SELECT 1 FROM auth_sessions a WHERE a.id=p_session AND a.provider_id=buyer AND a.access_hash=p_access AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.access_expires_at>clock_timestamp())
  THEN RAISE EXCEPTION 'prototype session unavailable' USING ERRCODE='28000'; END IF;
  new_order:='sub_'||replace(gen_random_uuid()::text,'-','');new_payment:='pay_'||replace(gen_random_uuid()::text,'-','');
  snap:=jsonb_build_object('id',variant,'catalogue_version','dynamic-pro-v1','plan','pro','paid_months',months,'price_rial',price::text,'potential_first_purchase_bonus_months',0);
  INSERT INTO subscription_orders(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version)
  VALUES(new_order,business,buyer,'dynamic-pro-v1',variant,snap,price,policy);
  INSERT INTO subscription_commercial_orders(order_id,epoch,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,payable_rial,variant_id,policy_version,commission_basis_points)
  VALUES(new_order,'dynamic-pro-v1',p_offer,seq,'pro',months,price,variant,price,variant,policy,9000);
  INSERT INTO money_payments(id,realm,actor_id,purpose,booking_id,amount,quantity,return_host,return_business_id)
  VALUES(new_payment,'provider',buyer,'subscription',NULL,price,0,'',NULL);
  UPDATE subscription_orders o SET payment_id=new_payment WHERE o.id=new_order;
  SET CONSTRAINTS subscription_dynamic_order_evidence,subscription_dynamic_payment_evidence,subscription_paid_evidence IMMEDIATE;
  receipt:=jsonb_build_object('order_id',new_order,'payment_id',new_payment);
 END IF;
 IF NOT EXISTS(SELECT 1 FROM auth_sessions a WHERE a.id=p_session AND a.provider_id=buyer AND a.access_hash=p_access AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.access_expires_at>clock_timestamp())
 THEN RAISE EXCEPTION 'prototype session unavailable' USING ERRCODE='28000'; END IF;
 UPDATE command_results c SET state='complete',status_code=200,response=receipt WHERE c.realm='provider' AND c.actor_id=buyer::text AND c.operation='subscription.purchase' AND c.logical_key=p_key AND c.state='in_flight';
 IF NOT FOUND THEN RAISE EXCEPTION 'prototype command receipt missing' USING ERRCODE='23514'; END IF;
 RETURN receipt;
END $$;
`

func TestRestrictedBaseCheckoutSyntheticPrototype(t *testing.T) {
	s, _, provider, _ := paymentLifecycleFixture(t)
	ctx := t.Context()
	dynamicFixtureEnabled(t, s)
	cfg := s.DB.Config()
	if cfg.ConnConfig.Host != "127.0.0.1" || cfg.ConnConfig.Database != "barbers_test" {
		t.Fatal("synthetic loopback required")
	}
	var schema string
	if e := s.DB.QueryRow(ctx, `SELECT current_schema()`).Scan(&schema); e != nil || !strings.HasPrefix(schema, "money_lifecycle_") {
		t.Fatal("isolated schema", e)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, e := s.DB.Exec(ctx, q, args...); e != nil {
			t.Fatal(e)
		}
	}
	other := commercialBuyer(t, s)
	sid, otherSid := identity.NewID("session"), identity.NewID("session")
	digest, otherDigest := sha256.Sum256([]byte("synthetic base checkout")), sha256.Sum256([]byte("synthetic other"))
	exec(`INSERT INTO auth_sessions(id,realm,provider_id,access_hash) VALUES($1,'provider',$2,$3),($4,'provider',$5,$6)`, sid, provider, digest[:], otherSid, other, otherDigest[:])
	capRole := "base_" + strings.ToLower(identity.NewID("cap"))
	readerRole := "base_" + strings.ToLower(identity.NewID("login"))
	cap, reader := pgx.Identifier{capRole}.Sanitize(), pgx.Identifier{readerRole}.Sanitize()
	ns := pgx.Identifier{schema}.Sanitize()
	password := identity.NewID("password") + identity.NewID("password")
	exec("CREATE ROLE " + cap + " NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION")
	exec("CREATE ROLE " + reader + " LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '" + password + "'")
	t.Cleanup(func() {
		if _, e := s.DB.Exec(context.Background(), "DROP OWNED BY "+reader+";DROP ROLE "+reader+";DROP OWNED BY "+cap+";DROP ROLE "+cap); e != nil {
			t.Error(e)
		}
	})
	exec("GRANT USAGE ON SCHEMA " + ns + " TO " + cap + "," + reader)
	for _, q := range []string{
		"GRANT SELECT(id,realm,provider_id,customer_id,access_hash,access_expires_at,expires_at,revoked_at),UPDATE(id) ON auth_sessions TO " + cap,
		"GRANT SELECT(id,account_kind),UPDATE(id) ON providers TO " + cap,
		"GRANT SELECT(id,owner_id),UPDATE(id) ON businesses TO " + cap,
		"GRANT SELECT(singleton,sales_enabled,policy_version,active_catalogue_version),UPDATE(singleton) ON subscription_controls TO " + cap,
		"GRANT SELECT(singleton,enabled),UPDATE(singleton) ON subscription_dynamic_admission TO " + cap,
		"GRANT SELECT(id,approved_gates,campaign_cohort_key,campaign_ends_at,campaign_id,campaign_starts_at) ON subscription_policy_versions TO " + cap,
		"GRANT SELECT(catalogue_version,offer_id,paid_months,plan,potential_first_purchase_bonus_months,price_rial) ON subscription_offers TO " + cap,
		"GRANT SELECT(id,business_id,provider_id,state,catalogue_version,offer_id,payment_id,price_rial),INSERT(id,business_id,provider_id,catalogue_version,offer_id,offer_snapshot,price_rial,policy_version),UPDATE(payment_id) ON subscription_orders TO " + cap,
		"GRANT SELECT(business_id) ON subscription_first_sales TO " + cap,
		"GRANT SELECT(order_id,offer_id,promotion_id,variant_id,payable_rial),INSERT(order_id,epoch,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,payable_rial,variant_id,policy_version,commission_basis_points) ON subscription_commercial_orders TO " + cap,
		"GRANT SELECT(order_id) ON subscription_promotion_reservations TO " + cap,
		"GRANT SELECT(id,current_revision,state,plan,scheduled_revision,scheduled_starts_at),UPDATE(id) ON subscription_commercial_offers TO " + cap,
		"GRANT SELECT(offer_id,revision,plan,paid_months,base_price_rial,starts_at,ends_at) ON subscription_commercial_revisions TO " + cap,
		"GRANT SELECT(offer_id,revision,variant_id) ON subscription_commercial_publications TO " + cap,
		"GRANT SELECT(promotion_id,revision,offer_id,offer_revision,state,variant_id,payable_rial,starts_at,ends_at) ON subscription_commercial_promotion_publications TO " + cap,
		"GRANT SELECT(order_id) ON subscription_checkout_attribution TO " + cap,
		"GRANT SELECT(id,realm,actor_id,purpose,amount,booking_id,quantity,state,created_at),INSERT(id,realm,actor_id,purpose,booking_id,amount,quantity,return_host,return_business_id) ON money_payments TO " + cap,
		"GRANT SELECT(realm,actor_id,operation,logical_key,request_hash,state,status_code,response),INSERT(realm,actor_id,operation,logical_key,request_hash,state),UPDATE(state,status_code,response) ON command_results TO " + cap,
	} {
		exec(q)
	}
	ownProvider := "id::text=current_setting('vaghty.provider_id',true)"
	ownBusiness := "owner_id::text=current_setting('vaghty.provider_id',true)"
	ownOrder := "provider_id::text=current_setting('vaghty.provider_id',true)"
	for _, x := range []struct{ table, pred string }{{"providers", ownProvider}, {"businesses", ownBusiness}, {"subscription_controls", "singleton"}, {"subscription_dynamic_admission", "singleton"}, {"subscription_commercial_offers", "state='active'"}} {
		exec("CREATE POLICY prototype_read ON " + x.table + " FOR SELECT TO " + cap + " USING(" + x.pred + ")")
		exec("CREATE POLICY prototype_lock ON " + x.table + " FOR UPDATE TO " + cap + " USING(" + x.pred + ") WITH CHECK(false)")
	}
	exec("CREATE POLICY prototype_update_binding ON subscription_orders FOR UPDATE TO " + cap + " USING(" + ownOrder + " AND state='awaiting_payment' AND payment_id IS NULL) WITH CHECK(" + ownOrder + " AND state='awaiting_payment' AND payment_id IS NOT NULL)")
	for _, table := range []string{"subscription_commercial_revisions", "subscription_commercial_publications", "subscription_commercial_promotion_publications"} {
		exec("CREATE POLICY prototype_catalogue_read ON " + table + " FOR SELECT TO " + cap + " USING(true)")
	}
	ownLink := "EXISTS(SELECT 1 FROM subscription_orders o WHERE o.id=order_id AND o.provider_id::text=current_setting('vaghty.provider_id',true))"
	for _, table := range []string{"subscription_commercial_orders", "subscription_promotion_reservations", "subscription_checkout_attribution"} {
		exec("CREATE POLICY prototype_own_link ON " + table + " FOR SELECT TO " + cap + " USING(" + ownLink + ")")
	}
	exec("CREATE POLICY prototype_link_insert ON subscription_commercial_orders FOR INSERT TO " + cap + " WITH CHECK(" + ownLink + " AND promotion_id IS NULL)")
	ownPay := "realm='provider' AND actor_id::text=current_setting('vaghty.provider_id',true)"
	exec("CREATE POLICY prototype_payment_read ON money_payments FOR SELECT TO " + cap + " USING(" + ownPay + ")")
	exec("CREATE POLICY prototype_payment_insert ON money_payments FOR INSERT TO " + cap + " WITH CHECK(" + ownPay + " AND purpose='subscription' AND state='created' AND quantity=0 AND booking_id IS NULL)")
	exec(syntheticBaseCheckout)
	exec("REVOKE ALL ON FUNCTION prototype_base_checkout(text,bytea,text,text,text,bigint) FROM PUBLIC")
	exec("ALTER FUNCTION prototype_base_checkout(text,bytea,text,text,text,bigint) SET search_path TO pg_catalog," + ns + ",pg_temp")
	exec("ALTER FUNCTION prototype_base_checkout(text,bytea,text,text,text,bigint) OWNER TO " + cap)
	exec("GRANT EXECUTE ON FUNCTION prototype_base_checkout(text,bytea,text,text,text,bigint) TO " + reader)
	t.Cleanup(func() {
		if _, e := s.DB.Exec(context.Background(), "DROP FUNCTION prototype_base_checkout(text,bytea,text,text,text,bigint)"); e != nil {
			t.Error(e)
		}
	})
	cfg.ConnConfig.User = readerRole
	cfg.ConnConfig.Password = password
	pool, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	read := func(session string, hash [32]byte, key, offer, variant string, price int64) (subscriptionCheckoutReceipt, error) {
		var raw []byte
		var out subscriptionCheckoutReceipt
		if e := pool.QueryRow(ctx, `SELECT prototype_base_checkout($1,$2,$3,$4,$5,$6)`, session, hash[:], key, offer, variant, price).Scan(&raw); e != nil {
			return out, e
		}
		e := json.Unmarshal(raw, &out)
		return out, e
	}
	key := identity.NewID("cmd")
	key = strings.ReplaceAll(key, ":", "_")
	out, e := read(sid, digest, key, "pro-monthly", "pro-monthly-r1", 9900000)
	if e != nil || out.OrderID == "" || out.PaymentID == "" {
		t.Fatal("base capability", e)
	}
	check := func(session string, hash [32]byte, k, offer, variant string, price int64, want string) {
		t.Helper()
		_, e := read(session, hash, k, offer, variant, price)
		var pe *pgconn.PgError
		if !errors.As(e, &pe) || pe.Code != want {
			t.Fatal("expected rejection", want, e)
		}
	}
	replay, e := read(sid, digest, key, "pro-monthly", "pro-monthly-r1", 9900000)
	if e != nil || replay != out {
		t.Fatal("replay", e)
	}
	check(sid, digest, key, "pro-monthly", "pro-monthly-r1", 10000000, "23514")
	check(sid, otherDigest, identity.NewID("cmd"), "pro-monthly", "pro-monthly-r1", 9900000, "28000")
	check(otherSid, otherDigest, identity.NewID("cmd"), "pro-monthly", "invalid-rev", 9900000, "23514")
	resumed, e := read(sid, digest, identity.NewID("cmd"), "pro-monthly", "pro-monthly-r1", 9900000)
	if e != nil || resumed != out {
		t.Fatal("pending resume", e)
	}
	var orders, payments, links, captures, grants, jobs, ledger int
	if e := s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders WHERE id=$1),(SELECT count(*) FROM money_payments WHERE id=$2 AND state='created'),(SELECT count(*) FROM subscription_commercial_orders WHERE order_id=$1),(SELECT count(*) FROM subscription_captures WHERE order_id=$1),(SELECT count(*) FROM subscription_grants WHERE source_order_id=$1),(SELECT count(*) FROM jobs WHERE dedupe_key LIKE '%'||$2||'%'),(SELECT count(*) FROM command_results WHERE actor_id=$3 AND operation='subscription.purchase')`, out.OrderID, out.PaymentID, fmt.Sprint(provider)).Scan(&orders, &payments, &links, &captures, &grants, &jobs, &ledger); e != nil || orders != 1 || payments != 1 || links != 1 || captures != 0 || grants != 0 || jobs != 0 || ledger != 2 {
		t.Fatal(orders, payments, links, captures, grants, jobs, ledger, e)
	}
	var storedHash []byte
	if e := s.DB.QueryRow(ctx, `SELECT request_hash FROM command_results WHERE actor_id=$1 AND operation='subscription.purchase' AND logical_key=$2`, fmt.Sprint(provider), key).Scan(&storedHash); e != nil {
		t.Fatal(e)
	}
	body, _ := json.Marshal(SubscriptionCheckout{OfferID: "pro-monthly", OfferRevision: "pro-monthly-r1", ExpectedPriceRial: "9900000"})
	wantHash := sha256.Sum256(body)
	if string(storedHash) != string(wantHash[:]) {
		t.Fatal("canonical receipt hash")
	}
	if _, e = pool.Exec(ctx, `SELECT * FROM command_results`); e == nil {
		t.Fatal("raw command ledger access")
	}
	if _, e = pool.Exec(ctx, `SELECT * FROM money_payments`); e == nil {
		t.Fatal("raw payments access")
	}
	// Provider-specific independent same-key lock contention.
	busyTx, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = busyTx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("%q/%q/%q/%q", "provider", fmt.Sprint(provider), "subscription.purchase", key)); e != nil {
		t.Fatal(e)
	}
	check(sid, digest, key, "pro-monthly", "pro-monthly-r1", 9900000, "40001")
	if e = busyTx.Rollback(ctx); e != nil {
		t.Fatal(e)
	}
	// Permission loss after attempted order/link must roll back the entire command.
	exec("REVOKE INSERT(amount) ON money_payments FROM " + cap)
	deniedKey := identity.NewID("cmd")
	check(otherSid, otherDigest, deniedKey, "pro-monthly", "pro-monthly-r1", 9900000, "42501")
	exec("GRANT INSERT(amount) ON money_payments TO " + cap)
	var partial int
	if e = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders WHERE provider_id=$1)+(SELECT count(*) FROM money_payments WHERE realm='provider' AND actor_id=$1)+(SELECT count(*) FROM command_results WHERE actor_id=$1::text AND operation='subscription.purchase')`, other).Scan(&partial); e != nil || partial != 0 {
		t.Fatal("permission rollback", partial, e)
	}
	// Actual fresh session expiry while a separate synthetic shop lock blocks admission.
	exec(`UPDATE auth_sessions SET access_expires_at=clock_timestamp()+interval '1 second' WHERE id=$1`, otherSid)
	lockTx, e := s.DB.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer lockTx.Rollback(context.Background())
	if _, e = lockTx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", other)); e != nil {
		t.Fatal(e)
	}
	expiryKey := identity.NewID("cmd")
	expired := make(chan error, 1)
	go func() {
		_, e := read(otherSid, otherDigest, expiryKey, "pro-monthly", "pro-monthly-r1", 9900000)
		expired <- e
	}()
	deadline := time.Now().Add(700 * time.Millisecond)
	for {
		var waiting bool
		if e = s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT prototype_base_checkout%')`).Scan(&waiting); e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("did not wait on shop lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(1100 * time.Millisecond)
	if e = lockTx.Commit(ctx); e != nil {
		t.Fatal(e)
	}
	var pe *pgconn.PgError
	if e = <-expired; !errors.As(e, &pe) || pe.Code != "28000" {
		t.Fatal("post-lock expiry", e)
	}
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM command_results WHERE actor_id=$1 AND operation='subscription.purchase' AND logical_key=$2`, fmt.Sprint(other), expiryKey).Scan(&partial); e != nil || partial != 0 {
		t.Fatal("expired command leak", partial, e)
	}
	exec(`UPDATE auth_sessions SET access_expires_at=clock_timestamp()+interval '15 minutes' WHERE id=$1`, otherSid)
	// A public or private applicable promotion must not fall through to base.
	exec(`INSERT INTO subscription_commercial_promotions(id,offer_id) VALUES('base-proof-promo','pro-monthly');
 INSERT INTO subscription_commercial_promotion_revisions(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,base_variant_id,kind,discount_value,payable_rial,label,starts_at,ends_at,total_limit,per_account_limit,eligibility) VALUES
 ('base-proof-promo',1,'pro-monthly',1,'pro',1,9900000,'pro-monthly-r1','fixed_price',3000000,3000000,'تخفیف آزمایش',clock_timestamp()-interval '10 minutes',clock_timestamp()+interval '10 minutes',1,1,'all');
 INSERT INTO subscription_offers(catalogue_version,offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months) VALUES('dynamic-pro-v1','promo-base-proof-promo-r1','pro',1,3000000,0);
 INSERT INTO subscription_commercial_promotion_publications(promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,variant_id) SELECT promotion_id,revision,offer_id,offer_revision,plan,paid_months,base_price_rial,payable_rial,starts_at,ends_at,'promo-base-proof-promo-r1' FROM subscription_commercial_promotion_revisions WHERE promotion_id='base-proof-promo'`)
	_, e = read(otherSid, otherDigest, identity.NewID("cmd"), "pro-monthly", "pro-monthly-r1", 9900000)
	if !errors.As(e, &pe) || pe.Code != "23514" || !strings.Contains(pe.Message, "promotional") {
		t.Fatal("promo base fallback", e)
	}
	exec(`UPDATE subscription_commercial_promotion_publications SET state='terminated' WHERE promotion_id='base-proof-promo'`)
	// The historical per-owner hourly rate includes other payment purposes.
	exec(`INSERT INTO money_payments(id,realm,actor_id,purpose,amount) SELECT 'rate_fixture_'||g::text,'provider',$1,'topup',1000 FROM generate_series(1,20) g`, other)
	_, e = read(otherSid, otherDigest, identity.NewID("cmd"), "pro-monthly", "pro-monthly-r1", 9900000)
	if !errors.As(e, &pe) || pe.Code != "23514" || !strings.Contains(pe.Message, "rate") {
		t.Fatal("rate", e)
	}
	exec(`DELETE FROM money_payments WHERE realm='provider' AND actor_id=$1 AND id LIKE 'rate_fixture_%'`, other)
	if e = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_orders WHERE provider_id=$1)+(SELECT count(*) FROM money_payments WHERE realm='provider' AND actor_id=$1)+(SELECT count(*) FROM command_results WHERE actor_id=$1::text AND operation='subscription.purchase')`, other).Scan(&partial); e != nil || partial != 0 {
		t.Fatal("negative experiments left partial financial rows", partial, e)
	}

	// Same logical command key is isolated per authenticated provider.
	second, e := read(otherSid, otherDigest, key, "pro-monthly", "pro-monthly-r1", 9900000)
	if e != nil || second.OrderID == "" || second == out {
		t.Fatal("second actor separate receipt", e)
	}
	if _, e = pool.Exec(ctx, `INSERT INTO command_results(realm,actor_id,operation,logical_key,request_hash,state) VALUES('provider','1','subscription.purchase','forbidden-key',decode(repeat('00',32),'hex'),'in_flight')`); e == nil {
		t.Fatal("raw login write")
	}
	var current string
	var super, bypass, inherit, member bool
	if e = pool.QueryRow(ctx, `SELECT current_user,rolsuper,rolbypassrls,rolinherit,pg_has_role(current_user,$1,'MEMBER') FROM pg_roles WHERE rolname=current_user`, capRole).Scan(&current, &super, &bypass, &inherit, &member); e != nil || current != readerRole || super || bypass || inherit || member {
		t.Fatal("role context", e)
	}

	exec(`UPDATE subscription_dynamic_admission SET enabled=false`)
	replay, e = read(sid, digest, key, "pro-monthly", "pro-monthly-r1", 9900000)
	if e != nil || replay != out {
		t.Fatal("historical exact replay after stop", e)
	}
	check(otherSid, otherDigest, identity.NewID("cmd"), "pro-monthly", "pro-monthly-r1", 9900000, "23514")
	exec(`UPDATE auth_sessions SET revoked_at=clock_timestamp() WHERE id=$1`, sid)
	check(sid, digest, key, "pro-monthly", "pro-monthly-r1", 9900000, "28000")
}
