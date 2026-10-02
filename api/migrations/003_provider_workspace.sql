CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE TABLE businesses (
 id text PRIMARY KEY,
 owner_id bigint NOT NULL UNIQUE REFERENCES providers(id),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 document jsonb NOT NULL CHECK(jsonb_typeof(document)='object'),
 published boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX business_discovery ON businesses(id) WHERE published;
CREATE TABLE locations (id text PRIMARY KEY, business_id text NOT NULL UNIQUE REFERENCES businesses(id));
CREATE TABLE practitioners (id text PRIMARY KEY, business_id text NOT NULL UNIQUE REFERENCES businesses(id), provider_id bigint NOT NULL REFERENCES providers(id));
CREATE TABLE shop_clients (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 name text NOT NULL CHECK(length(name) BETWEEN 1 AND 100),
 phone_key bytea NOT NULL,
 phone_cipher bytea NOT NULL,
 version bigint NOT NULL DEFAULT 1,
 UNIQUE(business_id,phone_key), UNIQUE(business_id,id)
);
CREATE TABLE appointments (
 id text PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 client_id text NOT NULL,
 service_id text NOT NULL,
 service_name text NOT NULL,
 price_rial bigint NOT NULL CHECK(price_rial>=0),
 starts_at timestamptz NOT NULL,
 ends_at timestamptz NOT NULL,
 status text NOT NULL DEFAULT 'confirmed' CHECK(status IN ('confirmed','cancelled')),
 version bigint NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(ends_at>starts_at),
 FOREIGN KEY(business_id,client_id) REFERENCES shop_clients(business_id,id),
 EXCLUDE USING gist(business_id WITH =, tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE (status='confirmed')
);
CREATE INDEX appointments_day ON appointments(business_id,starts_at);
CREATE TABLE shop_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 business_id text NOT NULL REFERENCES businesses(id),
 actor_id bigint NOT NULL REFERENCES providers(id),
 kind text NOT NULL,
 resource_id text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
