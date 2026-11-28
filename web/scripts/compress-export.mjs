import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { brotliCompressSync, constants, gzipSync } from 'node:zlib';

const root = resolve(import.meta.dirname, '../out');
const brotliOptions = { params: { [constants.BROTLI_PARAM_QUALITY]: 9 } };
let count = 0;
function visit(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const file = join(dir, entry.name);
    if (entry.isDirectory()) {
      visit(file);
      continue;
    }
    if (!/\.(html|js|css|svg|json|txt|xml|webmanifest)$/.test(entry.name)) continue;
    const raw = readFileSync(file);
    if (raw.length < 512) continue;
    const gzip = gzipSync(raw, { level: 9 });
    if (gzip.length < raw.length) writeFileSync(file + '.gz', gzip);
    const br = brotliCompressSync(raw, brotliOptions);
    if (br.length < Math.min(raw.length, gzip.length)) writeFileSync(file + '.br', br);
    count++;
  }
}
visit(root);
console.log(`Precompressed ${count} static files for negotiated delivery.`);
