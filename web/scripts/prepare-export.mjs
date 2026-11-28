import { resolve } from 'node:path';
import { bundleEntry } from './bundle-entry.mjs';

bundleEntry(resolve(import.meta.dirname, '../out'));
await import('./compress-export.mjs');
