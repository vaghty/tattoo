import { test } from "node:test";
import assert from "node:assert/strict";
import { date, gregorianDate, money, publicationStatus, tehranNoon } from "../lib/format.ts";
test("money retains exact Rial beyond Number precision", () => {
  assert.equal(money("90071992547409931"), "۹٬۰۰۷٬۱۹۹٬۲۵۴٬۷۴۰٬۹۹۳٫۱ تومان");
  assert.equal(money("2500000"), "۲۵۰٬۰۰۰ تومان");
  assert.equal(money("0"), "۰ تومان");
  assert.equal(money("1.5"), "نامشخص");
});
test("Persian calendar validates actual leap days and Tehran day boundaries", () => {
  assert.equal(gregorianDate("۱۴۰۵/۰۷/۲۹"), "2026-10-21");
  assert.equal(gregorianDate("۱۴۰۴/۱۲/۳۰"), null);
  assert.equal(gregorianDate("۱۴۰۵/۱۳/۰۱"), null);
  assert.equal(tehranNoon("2026-10-21"), "2026-10-21T08:30:00.000Z");
  assert.ok(date("2026-10-21T21:00:00Z").includes("۳۰"));
  assert.equal(date("invalid"), "—");
});

test("only explicit booleans establish publication status", () => {
  assert.equal(publicationStatus(true), "published");
  assert.equal(publicationStatus(false), "draft");
  for (const value of [undefined, null, 0, "false"]) {
    assert.equal(publicationStatus(value), "unavailable");
  }
});
