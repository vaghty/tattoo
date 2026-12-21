import test from 'node:test';
import assert from 'node:assert/strict';
import { offerJournal, offerLabel } from '../components/offers/action-journal.ts';
import { nextAttempt } from '../lib/api/command-attempt.ts';

function fixture(){
  const data = new Map();
  const storage = () => ({getItem:k=>data.get(k), setItem:(k,v)=>data.set(k,v), removeItem:k=>data.delete(k)});
  const journal = (scope='provider-A') => offerJournal(scope, storage);
  const attempt = () => nextAttempt('provider-A',null,{path:'/v1/provider/offers/abc-2/actions',
    options:{method:'POST',version:4,body:{action:'duplicate'}}});
  return {data,journal,attempt};
}

test('reload fences new writes and restores only the original scoped retry',()=>{
  const {journal,attempt}=fixture();
  const a=attempt();
  journal().save(a);
  const restored=journal().restore();
  assert.equal(offerLabel(restored),'کپی');
  assert.equal(journal('provider-B').restore(),null);
  assert.equal(nextAttempt(a.scope,restored,attempt()),null);
  assert.deepEqual(nextAttempt(a.scope,restored),a);
  const newer=attempt();
  journal().save(newer);
  journal().finish(a);
  assert.deepEqual(journal().restore(),newer);
  journal().finish(newer);
  assert.equal(journal().restore(),null);
});

test('rejects invalid snapshots and never stores credentials or free text',()=>{
  const {journal,data,attempt}=fixture();
  const a=attempt();
  a.options.csrf='secret';
  a.options.body.note='secret';
  journal().save(a);
  assert.equal(data.size,0);
  delete a.options.body.note;
  journal().save(a);
  const [[slot,raw]]=data;
  assert.ok(!raw.includes('secret'));
  for(const patch of [{id:'../bad'},{key:'bad'},{version:-1},{action:'delete'},{time:0},{time:Date.now()+60000}]){
    data.set(slot,JSON.stringify({...JSON.parse(raw),...patch}));
    assert.equal(journal().restore(),null);
  }
  data.set(slot,'{');
  assert.equal(journal().restore(),null);
  const blocked=offerJournal(a.scope,()=>{throw Error()});
  blocked.save(a);
  assert.equal(blocked.restore(),null);
  blocked.finish(a);
});