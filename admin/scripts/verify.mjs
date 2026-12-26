import { readdir, readFile, stat } from "node:fs/promises";
import assert from "node:assert/strict";
const routes = [
  "",
  "businesses",
  "businesses/show",
  "customers",
  "customers/show",
  "bookings",
  "bookings/show",
  "cases",
  "cases/show",
  "audit",
  "staff",
  "notifications",
  "transactions",
  "outgoing",
  "inbox",
  "policies",
  "reviews",
  "search",
  "activity",
  "system",
  "account",
  "manage",
  "monitoring",
  "offers",
  "subscriptions",
];
for (const route of routes) {
  const html = await readFile(
    `out/${route ? route + "/" : ""}index.html`,
    "utf8",
  );
  assert.match(html, /<html[^>]*lang="fa"[^>]*dir="rtl"/);
  assert.ok(!html.includes("biz_fixture"), "test record in production export");
}
async function noGit(dir) {
  for (const e of await readdir(dir, { withFileTypes: true })) {
    assert.notEqual(e.name, ".git", `nested Git metadata in ${dir}`);
    if (
      e.isDirectory() &&
      !["node_modules", ".next", "out", ".yarn", "test-results"].includes(
        e.name,
      )
    )
      await noGit(`${dir}/${e.name}`);
  }
}
await noGit(".");
await stat("../.git");
// Private bootstrap values must never reach the static browser artifact.
const privateEnv = await readFile("../.env", "utf8").catch(() => "");
const secrets = [
  ...privateEnv.matchAll(
    /^ADMIN_(?:BOOTSTRAP_PASSWORD|BOOTSTRAP_TOTP_SECRET|DEV_DATABASE_PASSWORD)=(.+)$/gm,
  ),
]
  .map(([, raw]) => {
    try {
      return JSON.parse(raw);
    } catch {
      return raw;
    }
  })
  .filter((value) => typeof value === "string" && value.length >= 16);
async function noSecrets(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = `${dir}/${entry.name}`;
    if (entry.isDirectory()) await noSecrets(path);
    else if (/\.(html|js|json|txt)$/.test(entry.name)) {
      const value = await readFile(path, "utf8");
      assert.ok(
        !secrets.some((secret) => value.includes(secret)),
        "private configuration leaked into browser export",
      );
    }
  }
}
await noSecrets("out");
const headers = JSON.parse(await readFile(".build/headers.json", "utf8"));
assert.ok(
  !headers["Content-Security-Policy"].includes(
    "script-src 'self' 'unsafe-inline'",
  ),
);
const nginxHeaders = await readFile(".build/headers.conf", "utf8");
const cspMap = await readFile(".build/csp-map.conf", "utf8");
assert.match(nginxHeaders, /add_header Content-Security-Policy "\$admin_csp" always;/);
for (const line of cspMap.split("\n")) {
  assert.ok(Buffer.byteLength(line) < 4000, "CSP exceeds the upstream header budget");
}
for (const route of routes) {
  assert.ok(
    cspMap.includes(`"/${route ? route + "/" : ""}index.html" "`),
    `missing security policy for ${route || "/"}`,
  );
}
const prd = await readFile(
    "../docs/admin-dashboard/Vaghty_Admin_Panel_PRD_v1.0.md",
    "utf8",
  ),
  matrix = await readFile("docs/feature-matrix.md", "utf8");
for (const [, id] of prd.matchAll(/^## ([A-J]\d{2}) — /gm))
  assert.ok(matrix.includes(`| ${id} |`), `${id} absent from matrix`);
console.log(
  `Verified ${routes.length} exported routes, RTL, security headers, feature coverage and parent/nested Git boundaries.`,
);
