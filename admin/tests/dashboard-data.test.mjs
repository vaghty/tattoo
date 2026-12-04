import test from "node:test";
import assert from "node:assert/strict";
import {
  CASE_PREVIEW_LIMIT,
  DASHBOARD_STALE_MS,
  casePreviewPath,
  dashboardCount,
  parseCasePreview,
  snapshotState,
  sourceTimestamp,
  tehranDateKey,
} from "../lib/dashboard-data.ts";

const AS_OF = "2026-12-04T20:45:00.123456Z";
const row = {
  id: "case_fixture",
  title: "پروندهٔ آزمون",
  status: "paused",
  priority: "urgent",
  owner_id: null,
  due_at: null,
};

test("queue filters use exact backend vocabulary and encoded staff ownership", () => {
  for (const [filter, expected] of [
    ["all", {}],
    ["urgent", { priority: "urgent" }],
    ["mine", { owner: "staff/id+scope" }],
    ["unassigned", { owner: "unassigned" }],
  ]) {
    const url = new URL(
      casePreviewPath(filter, "staff/id+scope"),
      "https://admin.invalid",
    );
    assert.equal(url.pathname, "/cases");
    assert.deepEqual(Object.fromEntries(url.searchParams), {
      limit: "5",
      status: "active",
      ...expected,
    });
  }
});

test("counters preserve valid zero and reject missing, nonnumeric or unsafe values", () => {
  assert.equal(dashboardCount(0), 0);
  assert.equal(dashboardCount(145), 145);
  for (const value of [
    null,
    undefined,
    "",
    "0",
    true,
    NaN,
    -1,
    0.1,
    Infinity,
    2 ** 53,
  ]) {
    assert.equal(dashboardCount(value), null);
  }
});

test("snapshot age uses source timestamps, and day keys follow Tehran midnight", () => {
  assert.equal(sourceTimestamp(AS_OF), AS_OF);
  assert.equal(tehranDateKey(AS_OF), "2026-12-05");
  assert.equal(tehranDateKey("2026-12-04T20:29:59Z"), "2026-12-04");
  const t = Date.parse(AS_OF);
  assert.equal(
    snapshotState(AS_OF, t + DASHBOARD_STALE_MS - 1).kind,
    "current",
  );
  assert.equal(snapshotState(AS_OF, t + DASHBOARD_STALE_MS).kind, "stale");
  assert.equal(snapshotState(AS_OF, t - 60_001).kind, "unknown");
  assert.equal(snapshotState("2026-12-04", t).kind, "unknown");
  assert.equal(sourceTimestamp("2026-02-31T07:00:00Z"), null);
  assert.equal(sourceTimestamp("2026-02-29T07:00:00Z"), null);
  assert.equal(sourceTimestamp("2028-02-29T07:00:00Z"), "2028-02-29T07:00:00Z");
  assert.equal(sourceTimestamp("2026-12-04T24:00:00Z"), null);
});

test("only a coherent server envelope is interpreted as empty or counted", () => {
  const count = CASE_PREVIEW_LIMIT + 3;
  const items = Array.from({ length: CASE_PREVIEW_LIMIT }, (_, n) => ({
    ...row,
    id: `case_fixture_${n}`,
  }));
  assert.equal(parseCasePreview({ total: 0, items: [] }).total, 0);
  assert.equal(
    parseCasePreview({ total: count, items, as_of: AS_OF }).total,
    count,
  );
  for (const broken of [
    {},
    { items: [] },
    { items: [], total: 1 },
    { items: [row], total: 0 },
    { items: [row, row], total: 2 },
    { items: [{ ...row, status: "resolved" }], total: 1 },
  ]) {
    assert.equal(parseCasePreview(broken), null);
  }
});

test("unknown owner/deadline is distinct from confirmed unassigned/no deadline", () => {
  const result = parseCasePreview({
    items: [row, { ...row, id: "unknown", due_at: "invalid", owner_id: "" }],
    total: 2,
  });
  assert.equal(result.rows[0].ownerID, null);
  assert.equal(result.rows[0].dueAt, null);
  assert.equal(result.rows[1].ownerID, undefined);
  assert.equal(result.rows[1].dueAt, undefined);
});
