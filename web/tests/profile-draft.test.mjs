import test from 'node:test';
import assert from 'node:assert/strict';
import {readDraft,writeDraft} from '../lib/setup/draft.ts';

test('tab drafts validate owner, revision, age, size and data before restore', t => {
 const data = new Map();
 const key = 'provider:name:one:4';
 const slot = 'draft:'+key;
 const previous = Object.getOwnPropertyDescriptor(globalThis,'sessionStorage');
 Object.defineProperty(globalThis,'sessionStorage',{configurable:true,value:{
  getItem:k=>data.get(k),setItem:(k,v)=>data.set(k,v),removeItem:k=>data.delete(k)
 }});
 t.after(()=>previous ? Object.defineProperty(globalThis,'sessionStorage',previous) : delete globalThis.sessionStorage);
 assert.equal(writeDraft(key,'آبی'),true);
 assert.equal(readDraft(key,''),'آبی');
 const stored = JSON.parse(data.get(slot));
 for (const patch of [{key:'provider:name:two:4'},{key:'provider:name:one:3'},
  {key:'customer:name:one:4'},{schema:2},{at:Date.now()-86400000},{value:{otp:'1234'}}]) {
  data.set(slot,JSON.stringify({...stored,...patch}));
  assert.equal(readDraft(key,'server'),'server');
  assert.equal(data.has(slot),false);
 }
 data.set(slot,'{');
 assert.equal(readDraft(key,'server'),'server');
 assert.equal(writeDraft(key,'x'.repeat(131072)),false);
 assert.equal(writeDraft('setup:a:b:1',{reference:'private'}),false);
 assert.equal(writeDraft('consultation:a:b:1','private'),false);
 assert.equal(data.size,0);
});
