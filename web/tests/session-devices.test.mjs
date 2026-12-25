import test from 'node:test';
import assert from 'node:assert/strict';
import {validSessionName,sessionDevice,sessionPage,mergeSessionPages,sessionRoster,sessionName} from '../lib/session-devices.ts';
const id=n=>'ses_0'+String(n).padStart(25,'0');
const row=(n,current=false,name='')=>({id:id(n),current,name,version:1,created_at:'2026-12-25T00:00:00Z',last_authenticated_at:null,expires_at:'2027-01-25T00:00:00Z',push_registered:false});
test('session names match bounded Unicode and preserve Persian joiners',()=>{
 assert.equal(validSessionName('گوشی‌من'),true);
 assert.equal(validSessionName('  اتاق  '),true);
 assert.equal(validSessionName(''),false);assert.equal(validSessionName('   '),false);
 assert.equal(validSessionName('ط'.repeat(65)),false);assert.equal(validSessionName('a\u202eb'),false);
 assert.equal(validSessionName('<b>تلفن</b>'),false);assert.equal(validSessionName('a\u0000b'),false);
 assert.equal(validSessionName('😀'.repeat(64)),true);assert.equal(validSessionName('😀'.repeat(65)),false);
});
test('display DTO keeps only documented fields and rejects malformed metadata',()=>{
 const source={...row(1,true),token:'fixture-not-retained',unknown:true};
 assert.deepEqual(sessionDevice(source),row(1,true));
 assert.equal(sessionName(row(1,true)),'نشست فعلی');
 assert.equal(sessionName(row(2)),'نشست بدون نام');
 assert.throws(()=>sessionDevice({...row(1,true),expires_at:'bad'}));
 assert.throws(()=>sessionDevice({...row(1,true),version:0}));
});
test('bounded pages verify cursor, uniqueness, current and order',()=>{
 const items=Array.from({length:30},(_,i)=>row(31-i));
 const first=sessionPage({items,next_cursor:id(2)});
 const second=sessionPage({items:[row(1,true)],next_cursor:''},id(2));
 const all=mergeSessionPages(first,second);
 assert.equal(all.items.length,31);assert.equal(all.next_cursor,'');
 assert.throws(()=>sessionPage({items:[row(1),row(1)],next_cursor:''}));
 assert.throws(()=>sessionPage({items:[row(1)],next_cursor:id(1)}));
 assert.throws(()=>sessionPage({items:[row(1)],next_cursor:''}));
 assert.throws(()=>sessionPage({items:[row(2,true)],next_cursor:''},id(2)));
 const changed={...all,items:[row(32),...all.items]};
 assert.notEqual(sessionRoster(all),sessionRoster(changed));
});


test('session timestamps require real RFC3339Nano instants with explicit timezone',()=>{
 for(const value of ['2024-02-29T23:59:59Z','2026-12-25T03:30:00+03:30','2026-12-25T03:30:00.1-08:00','2026-12-25T00:00:00.123456789Z']){
  const device={...row(1,true),created_at:value,last_authenticated_at:value,expires_at:value};
  assert.deepEqual(sessionDevice(device),device);
 }
 for(const value of ['1','2026-12-25','2026-12-25T00:00:00','2026-12-25T00:00:00Z\n','2026-02-29T00:00:00Z','1900-02-29T00:00:00Z','2026-04-31T00:00:00Z','2026-00-01T00:00:00Z','2026-01-00T00:00:00Z','2026-12-25T24:00:00Z','2026-12-25T00:60:00Z','2026-12-25T00:00:60Z','2026-12-25T00:00:00+24:00','2026-12-25T00:00:00+03:60','2026-12-25T00:00:00.1234567890Z','2026-12-25 00:00:00Z']){
  for(const field of ['created_at','expires_at','last_authenticated_at'])assert.throws(()=>sessionDevice({...row(1,true),[field]:value}),undefined,`${field}: ${value}`);
 }
 assert.throws(()=>sessionDevice({...row(1,true),last_authenticated_at:undefined}));
 assert.throws(()=>sessionDevice({...row(1,true),created_at:null}));
 assert.throws(()=>sessionDevice({...row(1,true),expires_at:null}));
 assert.equal(sessionDevice(row(1,true)).last_authenticated_at,null);
});
