import { createHash } from 'node:crypto';
import { readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs';
import { join, relative, sep } from 'node:path';

// These are anonymous, immutable-by-release Next export templates. Do not
// derive routes from a customer's navigation, public handles, or API replies.
// Payment/auth callbacks and unsubscribe deep links intentionally stay online.
export const shellRoutes = [
  '/', '/provider/', '/provider/calendar/', '/provider/services/',
  '/provider/profile/', '/provider/hours/', '/provider/clients/',
  '/provider/calendar/history/', '/provider/setup/', '/provider/account/',
  '/provider/reports/', '/provider/money/', '/provider/offers/',
  '/provider/campaigns/', '/provider/subscription/',
  '/discover/', '/business/', '/account/', '/wallet/', '/offers/', '/booking/',
  '/landing/', '/pricing/', '/help/', '/terms/', '/privacy/', '/login/',
];
const supportFiles = ['/offline.html', '/offline-runtime.js', '/offline-runtime.css', '/logo.svg', '/theme-icons.svg',
  '/manifest.webmanifest', '/icon-192.png', '/icon-512.png',
  '/fonts/vazirmatn-arabic.woff2', '/fonts/lalezar-arabic.woff2'];
const maxBytes = 12 * 1024 * 1024;
const maxFile = 1024 * 1024;
const maxEntries = 460;
const digest = value => createHash('sha256').update(value).digest('base64');
const list = dir => readdirSync(dir, { withFileTypes: true })
  .sort((a, b) => a.name < b.name ? -1 : a.name === b.name ? 0 : 1)
  .flatMap(e => e.isSymbolicLink() ? [] : e.isDirectory() ? list(join(dir, e.name)) : [join(dir, e.name)]);

export function generateOffline(root, source) {
  const entries = new Map();
  const add = (path, file = path) => {
    if (entries.has(path)) return;
    if (!/^\/[A-Za-z0-9_./-]*$/.test(path) || path.includes('..')) throw new Error('Unapproved offline file: ' + path);
    const bytes = readFileSync(join(root, file));
    if (bytes.length === 0 || bytes.length > maxFile) throw new Error('Offline file exceeds bounds: ' + path);
    entries.set(path, [digest(bytes), bytes.length]);
  };
  supportFiles.forEach(path => add(path));
  // Webpack uses a dot before lazy chunk digests and a hyphen for entry
  // chunks. Include both, and only the two known build-ID manifest files.
  const sharedStatic = /^\/_next\/static\/(?:chunks\/(?:[A-Za-z0-9_-]+\/)*[A-Za-z0-9_-]+[.-][\da-f]{16,24}\.js|css\/[\da-f]{16,24}\.css|[A-Za-z0-9_-]{10,40}\/_(?:ssg|build)Manifest\.js)$/;
  for (const route of shellRoutes) {
    const html = readFileSync(join(root, route, 'index.html'), 'utf8');
    // Warm primary route document and its first-paint dependencies first.
    for (const [, path] of html.matchAll(/(?:src|href)="(\/_next\/static\/[^"?#]+)"/g)) {
      if (sharedStatic.test(path)) add(path);
    }
    add(route, route + 'index.html');
    for (const file of readdirSync(join(root, route), { withFileTypes: true }).sort((a,b) => a.name < b.name ? -1 : 1)) {
      if (file.isFile() && /^(?:index|__next\.[A-Za-z0-9_.-]+)\.txt$/.test(file.name)) add(route + file.name);
    }
  }
  for (const file of list(join(root, '_next/static'))) {
    const path = '/' + relative(root, file).split(sep).join('/');
    if (sharedStatic.test(path)) add(path);
  }
  for (const file of list(join(root, 'images'))) {
    const path = '/' + relative(root, file).split(sep).join('/');
    if (/^\/images\/(?:landing\/(?:[A-Za-z0-9_-]+\/)?)?[A-Za-z0-9_-]+\.(?:avif|webp|svg|jpg|png)$/.test(path) && statSync(file).size <= 160 * 1024) add(path);
  }
  const bytes = [...entries.values()].reduce((total, pair) => total + pair[1], 0);
  if (bytes > maxBytes || entries.size > maxEntries) {
    throw new Error('Offline decoded shell budget exceeded: ' + entries.size + ' files, ' + bytes + ' bytes');
  }
  const byPath = Object.fromEntries(entries);
  const revision = createHash('sha256').update(source).update(JSON.stringify(byPath)).digest('hex').slice(0, 20);
  if (!source.includes('const BUILD = null;')) throw new Error('Offline manifest insertion point is missing.');
  writeFileSync(join(root, 'sw.js'), source.replace('const BUILD = null;', () =>
    'const BUILD = ' + JSON.stringify({ revision, bytes, entries: byPath }) + ';'));
  return { revision, files: entries.size, bytes };
}
