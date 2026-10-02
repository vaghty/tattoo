import { readFileSync, readdirSync, statSync } from "node:fs";
import { resolve, join } from "node:path";
import { gzipSync } from "node:zlib";
import assert from "node:assert/strict";

const root = resolve(import.meta.dirname, "../out");
// Add a route only when its complete feature is implemented.
const routes = ["/", "/landing/", "/booking/", "/login/", "/account/", "/provider/account/", "/provider/", "/provider/setup/", "/provider/calendar/", "/provider/clients/", "/provider/services/", "/provider/hours/", "/provider/profile/", "/business/", "/discover/"];
for (const route of routes) {
  const html = readFileSync(join(root, route, "index.html"), "utf8");
  assert.match(html, /<html[^>]*lang="fa"[^>]*dir="rtl"/);
  assert.equal((html.match(/id="main"/g) ?? []).length, 1, `${route}: one main`);
  assert.equal((html.match(/<h1(?:\s|>)/g) ?? []).length, 1, `${route}: one heading`);
  assert(!/fonts\.googleapis|fonts\.gstatic|NEXT_PUBLIC_|process\.env/.test(html), `${route}: unresolved config or remote font`);
  for (const [, asset] of html.matchAll(/(?:src|href)="(\/_next\/static\/[^"?]+)[^"]*"/g)) {
    assert(statSync(join(root, asset)).size > 0, `${route}: missing ${asset}`);
  }
}
for (const file of ["404.html", "manifest.webmanifest", "sw.js", "offline.html", "logo.svg", "icon-192.png", "icon-512.png", "fonts/vazirmatn-arabic.woff2", "fonts/lalezar-arabic.woff2"]) {
  assert(statSync(join(root, file)).size > 0, `missing ${file}`);
}
const manifest = JSON.parse(readFileSync(join(root, "manifest.webmanifest"), "utf8"));
assert.equal(manifest.start_url, "/");
function files(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap(e => e.isDirectory() ? files(join(dir, e.name)) : [join(dir, e.name)]);
}
const sizes = { js_gzip_bytes: 0, css_gzip_bytes: 0 };
for (const file of files(join(root, "_next/static"))) {
  if (file.endsWith(".js")) sizes.js_gzip_bytes += gzipSync(readFileSync(file)).length;
  if (file.endsWith(".css")) sizes.css_gzip_bytes += gzipSync(readFileSync(file)).length;
}
console.log(JSON.stringify({ routes: routes.length, ...sizes }));
console.log("Static export verified. These are aggregate asset sizes, not measured page performance.");
