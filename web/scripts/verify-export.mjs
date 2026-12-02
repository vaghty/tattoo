import { readFileSync, readdirSync, statSync } from "node:fs";
import { resolve, join } from "node:path";
import { gzipSync } from "node:zlib";
import assert from "node:assert/strict";

const root = resolve(import.meta.dirname, "../out");
const budgets = JSON.parse(readFileSync(resolve(import.meta.dirname, "../perf-budgets.json"), "utf8"));
// Add a route only when its complete feature is implemented.
const routes = ["/provider/subscription/", "/offers/", "/provider/offers/", "/pricing/", "/help/", "/privacy/", "/terms/", "/provider/reports/", "/wallet/", "/payment/", "/provider/money/", "/provider/campaigns/", "/unsubscribe/", "/", "/landing/", "/booking/", "/login/", "/account/", "/provider/account/", "/provider/", "/provider/setup/", "/provider/calendar/", "/provider/calendar/history/", "/provider/clients/", "/provider/services/", "/provider/hours/", "/provider/profile/", "/business/", "/discover/"];
assert.deepEqual(
  [...routes].sort(),
  Object.keys(budgets.routes).sort(),
  "perf-budgets.json routes must match the verified route list"
);

const gzipSize = (path) => {
  assert(statSync(path).isFile(), `missing asset ${path}`);
  return gzipSync(readFileSync(path)).length;
};
const assetsOf = (html, tagName, predicate) =>
  [...html.matchAll(new RegExp(`<${tagName}\\b[^>]*>`, "g"))]
    .map(([tag]) => tag)
    .filter(predicate)
    .map((tag) => tag.match(/\s(?:src|href)="([^"]+)"/)?.[1])
    .filter(Boolean);

const measurements = [];
const eagerAssets = new Set();
for (const route of routes) {
  const file = join(root, route, "index.html");
  assert(statSync(file).isFile(), `${route}: missing index.html in export`);
  const html = readFileSync(file, "utf8");
  assert.match(html, /<html[^>]*lang="fa"[^>]*dir="rtl"/);
  assert.equal((html.match(/id="main"/g) ?? []).length, 1, `${route}: one main`);
  assert.equal((html.match(/<h1(?:\s|>)/g) ?? []).length, 1, `${route}: one heading`);
  assert(!/fonts\.googleapis|fonts\.gstatic|NEXT_PUBLIC_|process\.env/.test(html), `${route}: unresolved config or remote font`);
  for (const [, asset] of html.matchAll(/(?:src|href)="(\/_next\/static\/[^"?]+)[^"]*"/g)) {
    assert(statSync(join(root, asset)).size > 0, `${route}: missing ${asset}`);
  }

  if (route.startsWith('/provider/') || ['/login/','/account/','/booking/','/offers/','/wallet/','/payment/','/unsubscribe/','/business/'].includes(route)) {
    assert.match(html, /<meta name="robots" content="noindex, nofollow"\/>/, `${route}: private/generic page must stay noindex`);
  }

  // Initial bytes a modern browser downloads: module scripts only (the
  // noModule polyfill is never fetched by module-capable browsers), plus
  // every stylesheet. Deduplicate because a browser fetches each URL once.
  const scripts = [...new Set(assetsOf(html, "script", (tag) => /\ssrc="\/_next\/static\/chunks\//.test(tag) && !/\bnoModule\b/i.test(tag) && !/polyfills-[^/]*\.js"/.test(tag)))];
  assert(scripts.length > 0 && scripts.length <= 2 && scripts.every(url => /\/entry-[a-f0-9]{24}\.js$/.test(url)), `${route}: expected at most two bundled startup scripts`);
  for (const asset of scripts) eagerAssets.add(asset);
  const styles = [...new Set(assetsOf(html, "link", (tag) => /\srel="stylesheet"/.test(tag) && /\shref="\/_next\/static\/css\//.test(tag)))];
  const measured = {
    js_gz: scripts.reduce((sum, asset) => sum + gzipSize(join(root, asset)), 0),
    css_gz: styles.reduce((sum, asset) => sum + gzipSize(join(root, asset)), 0),
    html_gz: gzipSize(file),
  };
  const budget = budgets.routes[route];
  const tolerance = budgets.tolerance_bytes ?? 0;
  for (const field of ["js_gz", "css_gz", "html_gz"]) {
    const over = measured[field] - budget[field] - tolerance;
    assert.ok(
      over <= 0,
      `${route}: ${field} is ${measured[field]} bytes, budget ${budget[field]} + tolerance ${tolerance} (${over} bytes over)`
    );
  }
  measurements.push({
    route,
    js_gz: measured.js_gz,
    css_gz: measured.css_gz,
    html_gz: measured.html_gz,
    scripts: scripts.length,
    styles: styles.length,
  });
}

// T2.3: the radix-ui barrel once put Avatar, Checkbox, Collapsible,
// DropdownMenu, ScrollArea and Tooltip into every route's eager graph. Import
// from the radix-ui subpaths (`radix-ui/dialog`, …) so unused primitives never
// come back. Revisit this list deliberately if a real feature needs one.
const UNUSED_RADIX_MARKERS = ["Avatar", "Checkbox", "Collapsible", "DropdownMenu", "ScrollArea", "Tooltip"];
for (const asset of eagerAssets) {
  const code = readFileSync(join(root, asset), "utf8");
  for (const marker of UNUSED_RADIX_MARKERS) {
    assert.ok(!code.includes(marker), `${asset}: unused radix-ui primitive "${marker}" is back in an eager chunk; import a radix-ui subpath instead of the barrel`);
  }
  assert.ok(!code.includes("barbers-notification-installation"), `${asset}: the push/device module is back in the eager graph; keep it behind the notification-dialog action`);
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
console.log(JSON.stringify({ routes: routes.length, eager_assets: eagerAssets.size, ...sizes }));
console.log(JSON.stringify({ measured: measurements }));
console.log("Static export verified against per-route budgets. These are shipped-asset bytes, not measured page performance.");
