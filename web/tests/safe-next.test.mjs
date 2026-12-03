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
    assert.equal(safeNext('/provider/subscription/?checkout=true#paid','provider'),'/provider/subscription/');
    assert.equal(safeNext('/provider/subscription/','customer'),'/account/');
    assert.equal(safeNext('/pricing/?plan=pro','customer'),'/account/');
  } finally { delete globalThis.window; }
});

test('provider resource returns preserve fixed realm and one opaque ID only',()=>{
 globalThis.window={location:{origin:'https://vaghty.test'}};
 try {
  assert.equal(safeNext('/payment/?realm=provider&id=pay_owned&start=1&next=https://evil.test#paid','provider'),'/payment/?realm=provider&id=pay_owned&start=1');
  assert.equal(safeNext('/booking/?realm=provider&id=apt_owned&phone=private','provider'),'/booking/?realm=provider&id=apt_owned');
  assert.equal(safeNext('/provider/offers/?private=draft','provider'),'/provider/offers/');
  assert.equal(safeNext('/provider/calendar/?date=2026-11-10&appointment=apt_owned&customer=private','provider'),'/provider/calendar/?date=2026-11-10&appointment=apt_owned');
  for(const value of ['/payment/?realm=customer&id=pay_owned','/payment/?realm=provider&id=a&id=b','/payment/?realm=provider&realm=customer&id=pay_owned','/payment/?realm=provider&id=https://evil.test','/booking/?id=apt_owned'])assert.equal(safeNext(value,'provider'),'/');
 }finally{delete globalThis.window}
});

test('checkout preserves single normalized invite and known offer through login and setup',()=>{
 globalThis.window={location:{origin:'https://vaghty.test'}};
 try {
  assert.equal(safeNext('/provider/subscription/?offer=pro-24m-v1&ref=Partner-ID&activated=1&redirect=https://untrusted.test','provider'),'/provider/subscription/?offer=pro-24m-v1&ref=partner-id');
  assert.equal(safeNext('/provider/subscription/?offer=basic-free&ref=a&ref=partner-id','provider'),'/provider/subscription/');
  assert.equal(safeNext('/provider/setup/?ref=partner-id&return=pro&phone=not-included','provider'),'/provider/setup/?ref=partner-id&return=pro');
  assert.equal(safeNext('/provider/setup/?ref=partner-id&return=pro&return=pro','provider'),'/provider/setup/');
  assert.equal(safeNext('/provider/subscription/?ref=partner-id','customer'),'/account/');
 } finally { delete globalThis.window; }
});
