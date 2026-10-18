import test from 'node:test';
import assert from 'node:assert/strict';
import { safeNext } from '../lib/safe-next.ts';

test('login preserves only approved destinations and a single explicit future plan',()=>{
  globalThis.window={location:{origin:'https://vaghty.test'}};
  try {
    for(const plan of ['pro','enterprise']) assert.equal(safeNext('/pricing/?plan='+plan+'&next=https://evil.test#join','provider'),'/pricing/?plan='+plan);
    for(const input of ['/pricing/?plan=free','/pricing/?plan=pro&plan=enterprise','/pricing/?subscribed=true']) assert.equal(safeNext(input,'provider'),'/pricing/');
    for(const input of ['https://evil.test/','//evil.test/','/\\evil.test/','/%2f%2fevil.test/','/provider/../wallet/','/pricing%2f']) assert.equal(safeNext(input,'provider'),'/');
    assert.equal(safeNext('/provider/reports/?from=secret','provider'),'/provider/reports/');
    assert.equal(safeNext('/pricing/?plan=pro','customer'),'/account/');
  } finally { delete globalThis.window; }
});
