-- Optional operator/local proof. Run only on an isolated synthetic database.
-- Not a migration and not an application query contract.
\set ON_ERROR_STOP on
BEGIN;
CREATE TEMP TABLE geo_fixture (
    id text PRIMARY KEY,
    position point,
    published boolean NOT NULL,
    current_revision integer NOT NULL,
    approved_revision integer NOT NULL
);
-- Public candidate selection is both a data visibility rule and partial index.
CREATE INDEX geo_fixture_visible_spatial
    ON geo_fixture USING gist (position)
    WHERE published AND position IS NOT NULL AND current_revision = approved_revision
      AND approved_revision > 0;
INSERT INTO geo_fixture VALUES
 ('eligible-center', point(51.40, 35.70), true, 1, 1),
 ('eligible-edge', point(51.42, 35.71), true, 2, 2),
 ('hidden-moved', point(51.40, 35.70), true, 2, 1),
 ('hidden-unconfirmed', point(51.40, 35.70), true, 1, 0),
 ('hidden-unpublished', point(51.40, 35.70), false, 1, 1),
 ('hidden-absent', NULL, true, 1, 1),
 ('outside', point(54.20, 33.25), true, 2, 2);
INSERT INTO geo_fixture
SELECT 'synthetic-' || n::text,
       point(50 + (n % 70)::double precision / 1000, 30 + (n / 70)::double precision / 1000),
       true, 1, 1
FROM generate_series(1, 20000) AS n;
ANALYZE geo_fixture;
DO $$
DECLARE result text[];
DECLARE execution json;
BEGIN
    SELECT array_agg(id ORDER BY id) INTO result
    FROM geo_fixture
    WHERE published AND position IS NOT NULL AND current_revision = approved_revision
      AND approved_revision > 0
      AND position <@ box(point(51.38, 35.69), point(51.42, 35.71));
    IF result IS DISTINCT FROM ARRAY['eligible-center','eligible-edge']::text[] THEN
        RAISE EXCEPTION 'Unexpected enclosure fixture outcome: %', result;
    END IF;
    EXECUTE 'EXPLAIN (FORMAT JSON) SELECT id FROM geo_fixture
        WHERE published AND position IS NOT NULL AND current_revision = approved_revision
          AND approved_revision > 0
          AND position <@ box(point(51.38, 35.69), point(51.42, 35.71))'
    INTO execution;
    IF position('geo_fixture_visible_spatial' IN execution::text) = 0 THEN
        RAISE EXCEPTION 'Fixture plan did not use the spatial index: %', execution;
    END IF;
END $$;
EXPLAIN (FORMAT TEXT, ANALYZE, BUFFERS)
SELECT id FROM geo_fixture
WHERE published AND position IS NOT NULL AND current_revision = approved_revision
  AND approved_revision > 0
  AND position <@ box(point(51.38, 35.69), point(51.42, 35.71));
ROLLBACK;
