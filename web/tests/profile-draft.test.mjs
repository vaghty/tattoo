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
  {key:'customer:name:one:4'},{schema:2},{at:Date.now()+86400000},{private:'unknown'},{at:Date.now()-86400000},{value:{otp:'1234'}}]) {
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

test('quota failure removes only the stale revision slot', t => {
 const data = new Map();
 const previous = Object.getOwnPropertyDescriptor(globalThis,'sessionStorage');
 let full=false;
 Object.defineProperty(globalThis,'sessionStorage',{configurable:true,value:{
  getItem:k=>data.get(k),removeItem:k=>data.delete(k),setItem(k,v){
   if(full)throw new DOMException('Full','QuotaExceededError');
   data.set(k,v);
  }
 }});
 t.after(()=>previous ? Object.defineProperty(globalThis,'sessionStorage',previous) : delete globalThis.sessionStorage);
 const current='username:a:shop:1';
 const other='username:a:other:1';
 assert.equal(writeDraft(current,'first'),true);
 assert.equal(writeDraft(other,'other'),true);
 full=true;
 assert.equal(writeDraft(current,'edited'),false);
 assert.equal(readDraft(current,'server'),'server');
 assert.equal(readDraft(other,'server'),'other');
 assert.equal(readDraft('username:b:other:1','server'),'server');
 assert.equal(readDraft('username:a:other:2','server'),'server');
});
