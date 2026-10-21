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
  "search",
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
const headers = JSON.parse(await readFile(".build/headers.json", "utf8"));
assert.ok(
  !headers["Content-Security-Policy"].includes(
    "script-src 'self' 'unsafe-inline'",
  ),
);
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
