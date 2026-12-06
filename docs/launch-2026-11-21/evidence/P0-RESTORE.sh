set -eu
export PGHOST=/tmp
initdb -D /tmp/pg >/dev/null
pg_ctl -D /tmp/pg -o "-k /tmp" -l /tmp/pg.log -w start
createdb source_fixture
createdb restored_fixture
for migration in /migrations/[0-9]*.sql; do
 # Match the application runner: apply every migration atomically.
 psql -Xq --single-transaction -v ON_ERROR_STOP=1 -d source_fixture -f "$migration" >/dev/null
done
psql -Xq -v ON_ERROR_STOP=1 -d source_fixture <<'SQL'
INSERT INTO providers(public_id,phone_key,phone_cipher) VALUES('synthetic','x','y');
INSERT INTO businesses(id,owner_id,document) SELECT 'fixture',id,'{}' FROM providers;
INSERT INTO shop_media(id,business_id,mime,data,width,height) VALUES('blob','fixture','image/png',decode('00ffaba100','hex'),1,1);
INSERT INTO shop_media_profile(business_id,avatar_media_id) VALUES('fixture','blob');
INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('system','fixture','test','blob','restore rehearsal','synthetic');
INSERT INTO customers(public_id,phone_key,phone_cipher) VALUES('synthetic-customer','a','b');
INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES('client','fixture','fixture','a','b');
INSERT INTO appointments(id,business_id,client_id,customer_id,service_id,service_name,price_rial,starts_at,ends_at,status,payment_mode,payment_status,online_rial)
SELECT 'appointment','fixture','client',id,'s','fixture',1000000,'2030-01-01 12:00Z','2030-01-01 12:30Z','confirmed','wallet','paid',200000 FROM customers;
INSERT INTO money_payments(id,realm,actor_id,purpose,amount,state) SELECT 'funds','customer',id,'topup',300000,'paid' FROM customers;
INSERT INTO money_lots(payment_id,customer_id,amount,available) SELECT 'funds',id,300000,100000 FROM customers;
INSERT INTO money_booking_lots(booking_id,payment_id,amount) VALUES('appointment','funds',200000);
INSERT INTO money_accounts(id) SELECT 'customer:'||id FROM customers;
INSERT INTO money_accounts(id) VALUES('booking:appointment');
INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) SELECT 'funds-credit','system:clearing','customer:'||id,300000,'wallet.funded','funds' FROM customers;
INSERT INTO money_transfers(id,debit,credit,amount,kind,reference) SELECT 'deposit','customer:'||id,'booking:appointment',200000,'booking.deposit','appointment' FROM customers;
SQL
pg_dump -d source_fixture --format=custom --no-owner --no-acl -f /tmp/fixture.dump
pg_restore --list /tmp/fixture.dump >/dev/null
pg_restore --exit-on-error --single-transaction --no-acl --no-owner -d restored_fixture /tmp/fixture.dump
for db in source_fixture restored_fixture; do
 psql -XAtq -v ON_ERROR_STOP=1 -d "$db" > "/tmp/$db.check" <<'SQL'
SELECT count(*),sum(price_rial) FROM subscription_offers WHERE catalogue_version='basic-2026-11-14-v1';
SELECT offer_id,plan,paid_months,price_rial,potential_first_purchase_bonus_months FROM subscription_offers WHERE catalogue_version='basic-pro-2026-11-21-v1' ORDER BY offer_id;
SELECT active_catalogue_version,sales_enabled FROM subscription_controls;
SELECT count(*),encode(sha256(data),'hex') FROM shop_media JOIN shop_media_profile ON shop_media.business_id=shop_media_profile.business_id AND shop_media.id=avatar_media_id GROUP BY data;
SELECT count(*) FROM audit_entries WHERE request_id='synthetic';
SELECT count(*) FROM pg_constraint WHERE NOT convalidated;
SELECT a.status,a.payment_status,a.price_rial,a.online_rial,b.amount,l.amount,l.available,p.amount,t.amount,escrow.balance,wallet.balance FROM appointments a
JOIN money_booking_lots b ON b.booking_id=a.id AND NOT b.returned
JOIN money_lots l ON l.payment_id=b.payment_id AND l.customer_id=a.customer_id
JOIN money_payments p ON p.id=l.payment_id AND p.actor_id=a.customer_id AND p.state='paid'
JOIN money_accounts escrow ON escrow.id='booking:'||a.id
JOIN money_accounts wallet ON wallet.id='customer:'||a.customer_id
JOIN money_transfers t ON t.reference=a.id AND t.debit=wallet.id AND t.credit=escrow.id
WHERE a.business_id='fixture' AND a.client_id='client';
SELECT sum(balance),count(*) FROM money_accounts;
SQL
done
cmp /tmp/source_fixture.check /tmp/restored_fixture.check
grep -Fxq '4|72600000' /tmp/restored_fixture.check
grep -Fxq 'basic-free|basic|0|0|0' /tmp/restored_fixture.check
grep -Fxq 'pro-monthly-v1|pro|1|9900000|0' /tmp/restored_fixture.check
grep -Fxq 'basic-2026-11-14-v1|f' /tmp/restored_fixture.check
grep -Fxq 'confirmed|paid|1000000|200000|200000|300000|100000|300000|200000|200000|100000' /tmp/restored_fixture.check
grep -Eq '^0[|][1-9][0-9]*$' /tmp/restored_fixture.check
cat /tmp/restored_fixture.check
wc -c /tmp/fixture.dump
