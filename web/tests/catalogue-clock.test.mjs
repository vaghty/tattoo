import test from 'node:test';
import assert from 'node:assert/strict';
import {catalogueDeadline} from '../lib/catalogue-clock.ts';
test('public and provider timing uses one monotonic deadline independent of wall clock and counts request delay',()=>{
 const snapshot='2026-12-26T12:00:00Z';
 assert.equal(catalogueDeadline(100,snapshot,'2026-12-26T12:00:02Z'),2100);
 assert.equal(catalogueDeadline(100,snapshot,'2026-12-26T12:03:00Z'),60100);
 assert.equal(catalogueDeadline(100,snapshot,null),60100);
 assert.equal(catalogueDeadline(100,snapshot),60100);
 assert.ok(catalogueDeadline(100,snapshot,'2026-12-26T12:00:00.001Z')<150);
});
