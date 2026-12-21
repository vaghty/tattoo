import test from 'node:test';
import assert from 'node:assert/strict';
import { nextAttempt } from '../lib/api/command-attempt.ts';

test('only explicit retry can dispatch a pending command and it owns the nested document', () => {
  const options = {method:'PATCH',version:7,body:{document:{services:[{name:'قبل'}]}}};
  const a = nextAttempt('provider', null, {path:'/a', options});
  const snapshot = structuredClone(a);
  options.body.document.services[0].name = 'بعد';
  options.version++;
  assert.equal(nextAttempt('provider', a, {path:'/b',options}), null);
  assert.equal(nextAttempt('provider', a, {path:'/a',options}), null);
  assert.deepEqual(nextAttempt('provider', a), snapshot);
  const b = nextAttempt('provider', null, {path:'/b', options});
  assert.notEqual(b.options.key, a.options.key);
  assert.equal(b.options.version, 8);
});

test('retry cannot cross a session boundary or recreate a resolved command', () => {
  const deletion = nextAttempt('customer-1', null, {path:'/vote', options:{method:'DELETE',version:3}});
  assert.equal(nextAttempt('customer-2', deletion), null);
  assert.equal(nextAttempt('', deletion), null);
  assert.equal(nextAttempt('customer-1', null), null);
  assert.equal(nextAttempt('customer-1', deletion).options.method, 'DELETE');
});
