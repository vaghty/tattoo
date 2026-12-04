import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { bundleEntry } from './bundle-entry.mjs';
import { generateOffline } from './generate-offline.mjs';

const root = resolve(import.meta.dirname, '../out');
bundleEntry(root);
const shell = generateOffline(root, readFileSync(resolve(import.meta.dirname, '../public/sw.js'), 'utf8'));
console.log('Versioned offline shell:', JSON.stringify(shell));
await import('./compress-export.mjs');
