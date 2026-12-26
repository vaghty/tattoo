import test from "node:test";
import assert from "node:assert/strict";
import {
  unsigned,
  tomanToRial,
  rialToToman,
  tehranInstant,
  tehranLocal,
} from "../lib/subscription-commerce.ts";
test("commercial amounts use exact Rial strings", () => {
  assert.equal(tomanToRial("۹۹۰۰۰۰"), "9900000");
  assert.equal(tomanToRial("٦٠٠٠٠٠٠"), "60000000");
  assert.equal(tomanToRial("1000000000"), "10000000000");
  assert.equal(rialToToman("60000000"), "6000000");
  assert.equal(rialToToman("0"), "0");
  for (const x of ["0", "1.2", "1e3", "-1", "1,000", "1000000001", ""])
    assert.throws(() => tomanToRial(x));
  for (const x of ["01", "9", "10000000010", "1e2"])
    assert.throws(() => rialToToman(x));
  assert.equal(unsigned("۲۴", 24, 1), 24);
  assert.throws(() => unsigned("25", 24, 1));
});
test("Tehran scheduling round trips independently of browser timezone", () => {
  assert.equal(tehranInstant("2026-12-27T00:00"), "2026-12-26T20:30:00.000Z");
  assert.equal(
    tehranLocal(new Date("2026-12-26T20:30:00.000Z")),
    "2026-12-27T00:00",
  );
  for (const x of [
    "2026-02-30T12:00",
    "2026-12-27T24:00",
    "",
    "2026-12-27T00:00Z",
  ])
    assert.throws(() => tehranInstant(x));
});
