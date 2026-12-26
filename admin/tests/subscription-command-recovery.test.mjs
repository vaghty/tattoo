import test from "node:test";
import assert from "node:assert/strict";
import {
  readRecovery,
  setRecovery,
  clearRecovery,
} from "../lib/subscription-command-recovery.ts";
function store() {
  const m = new Map();
  return {
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => m.set(k, v),
    removeItem: (k) => m.delete(k),
    m,
  };
}
test("opaque receipt locator survives reload without storing body or credentials", () => {
  const s = store();
  const r = { actor: "adm_a", operation: "offer", key: "fixture-key-1" };
  setRecovery(s, r);
  assert.deepEqual(readRecovery(s), r);
  assert.deepEqual(Object.keys(JSON.parse([...s.m.values()][0])).sort(), [
    "actor",
    "key",
    "operation",
  ]);
  assert.throws(() => setRecovery(s, { ...r, key: "fixture-key-2" }));
  assert.throws(() => clearRecovery(s, { ...r, actor: "adm_b" }));
  setRecovery(s, r);
  clearRecovery(s, r);
  assert.equal(readRecovery(s), null);
});
test("malformed or unavailable locator fails closed", () => {
  const s = store();
  assert.throws(() =>
    setRecovery(s, { actor: "a", operation: "wallet", key: "fixture-key" }),
  );
  assert.throws(() =>
    setRecovery(s, {
      actor: "a",
      operation: "offer",
      key: "fixture-key",
      body: "private",
    }),
  );
  s.setItem("vaghty.commerce.pending.v1", "{broken");
  assert.throws(() => readRecovery(s));
  assert.throws(() =>
    setRecovery(
      { getItem: () => null, setItem: () => {}, removeItem: () => {} },
      { actor: "a", operation: "offer", key: "fixture-key" },
    ),
  );
});
