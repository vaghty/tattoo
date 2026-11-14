import { test } from "node:test";
import assert from "node:assert/strict";
import { api, ApiError, setCurrentSession } from "../lib/api.ts";
const p = { id: "adm_test", expires_at: "2030-01-01", csrf_token: "test-csrf" };
test("private requests use same-origin cookies/no-store and mutation CSRF", async () => {
  const original = globalThis.fetch;
  setCurrentSession(p);
  try {
    globalThis.fetch = async (url, options) => {
      assert.equal(url, "/v1/admin/cases");
      assert.equal(options.credentials, "same-origin");
      assert.equal(options.cache, "no-store");
      assert.equal(options.headers.get("X-CSRF-Token"), p.csrf_token);
      return Response.json({ id: "case_test" });
    };
    assert.deepEqual(await api("/cases", { method: "POST", body: "{}" }), {
      id: "case_test",
    });
  } finally {
    globalThis.fetch = original;
    setCurrentSession(null);
  }
});
test("late responses cannot restore data after session replacement", async () => {
  const original = globalThis.fetch;
  setCurrentSession(p);
  let release;
  globalThis.fetch = () => new Promise((resolve) => (release = resolve));
  try {
    const pending = api("/bookings");
    setCurrentSession({ ...p, id: "adm_other" });
    release(Response.json({ items: [{ id: "private_old" }] }));
    await assert.rejects(
      pending,
      (e) => e instanceof ApiError && e.code === "admin.session_changed",
    );
  } finally {
    globalThis.fetch = original;
    setCurrentSession(null);
  }
});
test("ambiguous writes and non-JSON success never become success", async () => {
  const original = globalThis.fetch;
  try {
    globalThis.fetch = async () => {
      throw new Error("network");
    };
    await assert.rejects(
      api("/cases", { method: "POST", body: "{}" }),
      (e) => e.statusCode === 0 && e.code === "network.unknown",
    );
    globalThis.fetch = async () => new Response("proxy page", { status: 200 });
    await assert.rejects(
      api("/cases", { method: "POST", body: "{}" }),
      (e) => e.code === "admin.invalid_response",
    );
  } finally {
    globalThis.fetch = original;
  }
});

test("simultaneous access checks share one request and do not cache success", async () => {
  const { checkSession } = await import("../lib/api.ts");
  const original = globalThis.fetch;
  let calls = 0,
    release;
  globalThis.fetch = () => {
    calls++;
    return new Promise((resolve) => {
      release = resolve;
    });
  };
  try {
    const a = checkSession(),
      b = checkSession();
    assert.equal(calls, 1);
    release(Response.json(p));
    assert.deepEqual(await a, p);
    assert.deepEqual(await b, p);
    const c = checkSession();
    assert.equal(calls, 2);
    release(Response.json(p));
    await c;
  } finally {
    globalThis.fetch = original;
    setCurrentSession(null);
  }
});
test("early startup response is consumed without a second access request", async () => {
  const { checkSession } = await import("../lib/api.ts");
  const original = globalThis.fetch,
    originalWindow = globalThis.window;
  globalThis.window = {
    __vaghtySessionBootstrap: {
      startedAt: Date.now(),
      result: Promise.resolve({ response: Response.json(p) }),
    },
  };
  globalThis.fetch = () => {
    throw new Error("duplicate session request");
  };
  try {
    assert.deepEqual(await checkSession(), p);
    assert.equal(globalThis.window.__vaghtySessionBootstrap, undefined);
  } finally {
    globalThis.fetch = original;
    globalThis.window = originalWindow;
    setCurrentSession(null);
  }
});
