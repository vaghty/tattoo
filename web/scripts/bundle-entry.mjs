// Consolidate only the classic, same-origin webpack scripts declared by the
// static export. Keep the original chunks for client navigation and lazy imports.
import { createHash } from 'node:crypto';
import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const script = /<script src="(\/_next\/static\/chunks\/[A-Za-z0-9_./-]+\.js)" (?:id="_R_" )?async=""><\/script>/g;

function documents(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap(entry => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return entry.name === '_next' ? [] : documents(path);
    return entry.name.endsWith('.html') ? [path] : [];
  });
}

export function bundleEntry(root) {
  const pages = documents(root).map(file => {
    const html = readFileSync(file, 'utf8');
    const chunks = [...html.matchAll(script)].map(match => match[1]);
    return { file, html, chunks };
  }).filter(page => page.chunks.length);
  if (!pages.length) throw new Error('Expected Next.js entry scripts in the web export');
  const common = pages[0].chunks.filter(chunk => pages.every(page => page.chunks.includes(chunk)));
  if (!common.some(chunk => chunk.includes('/webpack-'))) throw new Error('Expected shared webpack runtime');

  function pack(chunks) {
    // Each original file has its own directive prologue. In particular, webpack
    // entrypoints assign a global in non-strict code alongside strict modules.
    const code = chunks.map(chunk => {
      const source = readFileSync(join(root, chunk), 'utf8');
      return '(function(){\n' + source + '\n}).call(self);';
    }).join('\n');
    const digest = createHash('sha256').update(code).digest('hex').slice(0, 24);
    const url = '/_next/static/chunks/entry-' + digest + '.js';
    writeFileSync(join(root, url), code);
    return url;
  }

  const shared = pack(common);
  for (const { file, html, chunks } of pages) {
    const local = chunks.filter(chunk => !common.includes(chunk));
    const entries = local.length ? [pack(local), shared] : [shared];
    // Register the route before activating the shared runtime, so hydration
    // can use these modules without requesting their separate chunk URLs.
    const tags = entries.map(url => '<script defer="" fetchpriority="high" src="' + url + '"></script>').join('');
    const next = html.replace(script, '').replace(/<link\b[^>]*as="script"[^>]*>/g, tag =>
      chunks.some(chunk => tag.includes('href="' + chunk + '"')) ? '' : tag);
    writeFileSync(file, next.replace(/<meta charSet="utf-8"\s*\/>/i, match => match + tags));
  }
}
