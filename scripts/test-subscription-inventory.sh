#!/bin/sh
# Run inside an isolated PostgreSQL test instance with local psql access.
set -eu
cd "$(dirname "$0")"
result=$(psql -X -qAt -v ON_ERROR_STOP=1 <<'SQL'
CREATE TEMP TABLE subscription_offers(catalogue_version text, offer_id text, plan text, price_rial bigint);
CREATE TEMP TABLE subscription_orders(id text, business_id text, state text, catalogue_version text, offer_id text);
CREATE TEMP TABLE subscription_captures(order_id text, captured_rial bigint);
CREATE TEMP TABLE subscription_grants(business_id text, source_order_id text, state text, ends_at timestamptz);
\i subscription-inventory.sql
INSERT INTO subscription_offers VALUES ('v1','m','basic',3300000),('v2','m','pro',9900000);
INSERT INTO subscription_orders VALUES ('a','one','paid','v1','m'),('b','one','review','v1','m'),('c','two','paid','v2','m');
INSERT INTO subscription_captures VALUES ('a',3300000),('c',9900000);
INSERT INTO subscription_grants VALUES
 ('one','a','active',now()+interval '2 months'),('one','a','pending_policy',NULL),
 ('two','c','active',now()+interval '1 year'),('three',NULL,'active',now()-interval '1 day'),
 ('four',NULL,'revoked',now()+interval '1 year');
\i subscription-inventory.sql
SQL
)
expected='0|0|0|0|0|0|0|0|0|0|0
1|2|1|1|1|3300000|4|2|1|1|1'
if [ "$result" != "$expected" ]; then
    printf 'Unexpected inventory result\n%s\n' "$result" >&2
    exit 1
fi
echo 'PASS empty and mixed catalogue inventories'
