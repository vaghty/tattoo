import { createHash } from "node:crypto";
import { readdir, readFile, mkdir, writeFile } from "node:fs/promises";
import { join, relative, sep } from "node:path";
async function htmlFiles(dir) {
  const result = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) result.push(...(await htmlFiles(path)));
    else if (path.endsWith(".html")) result.push(path);
  }
  return result;
}
const hashes = new Set();
const routePolicies = new Map();
const policy = (scripts) =>
  `default-src 'none'; script-src ${["'self'", ...scripts].join(" ")}; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none';`;
for (const file of await htmlFiles("out")) {
  const html = await readFile(file, "utf8");
  const routeHashes = new Set();
  for (const match of html.matchAll(
    /<script\b([^>]*)>([\s\S]*?)<\/script>/gi,
  )) {
    if (!/\bsrc\s*=/.test(match[1]) && match[2]) {
      const hash = `'sha256-${createHash("sha256").update(match[2]).digest("base64")}'`;
      routeHashes.add(hash);
      hashes.add(hash);
    }
  }
  const uri = "/" + relative("out", file).split(sep).join("/");
  if (!/^\/[\w./-]+$/.test(uri)) throw new Error(`Invalid export URI: ${uri}`);
  const routePolicy = policy(routeHashes);
  routePolicies.set(uri, routePolicy);
  if (uri.endsWith("/index.html")) {
    routePolicies.set(uri.slice(0, -"index.html".length), routePolicy);
  }
}
const headers = {
  "Content-Security-Policy": policy(hashes),
  "X-Content-Type-Options": "nosniff",
  "Referrer-Policy": "no-referrer",
  "X-Frame-Options": "DENY",
  "X-Robots-Tag": "noindex, nofollow, noarchive",
  "Permissions-Policy": "camera=(), microphone=(), geolocation=()",
};
await mkdir(".build", { recursive: true });
await writeFile(".build/headers.json", JSON.stringify(headers, null, 2));
await writeFile(
  ".build/headers.conf",
  Object.entries(headers)
    .map(([key, value]) =>
      `add_header ${key} "${key === "Content-Security-Policy" ? "$admin_csp" : value}" always;`,
    )
    .join("\n") + "\n",
);
// Scope the inline-script hashes to the page that uses them so each upstream
// response fits the ingress header buffer as the static export grows.
await writeFile(
  ".build/csp-map.conf",
  [
    "map $uri $admin_csp {",
    `  default "${policy([])}";`,
    ...Array.from(routePolicies, ([uri, value]) => `  "${uri}" "${value}";`),
    "}",
    "",
  ].join("\n"),
);
process.stdout.write(
  `Prepared security headers with ${hashes.size} static script hashes.\n`,
);
