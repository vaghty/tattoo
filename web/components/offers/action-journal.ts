import type { Attempt } from '../../lib/api/command-attempt';

const actions = new Map([
  ['pause','توقف'], ['publish','انتشار'], ['resume','ادامه'],
  ['duplicate','کپی'], ['archive','بایگانی'],
]);
const lifetime = 30 * 60_000;

export function offerLabel(attempt: Attempt) {
  return actions.get((attempt.options.body as {action:string}).action);
}

// Only persist a closed list of offer operations, never arbitrary command bodies.
export function offerJournal(scope: string, storage = () => window.sessionStorage) {
  const slot = 'vaghty:offer:v1:' + scope;
  function restore(): Attempt | null {
    if (!scope) return null;
    try {
      const raw = storage().getItem(slot);
      if (!raw) return null;
      const {id, action, version, key, time} = JSON.parse(raw);
      const age = Date.now() - time;
      if (typeof id === 'string' && /^[a-zA-Z0-9_-]{1,128}$/.test(id) &&
          actions.has(action) && Number.isSafeInteger(version) && version > 0 &&
          typeof key === 'string' && /^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i.test(key) &&
          Number.isSafeInteger(time) && age >= 0 && age < lifetime) {
        return {scope, path:'/v1/provider/offers/'+id+'/actions',
          options:{method:'POST', version, key, body:{action}}};
      }
      storage().removeItem(slot);
    } catch { /* Storage may be disabled or corrupt. */ }
    return null;
  }
  return {
    restore,
    save(a: Attempt) {
      const id = /^\/v1\/provider\/offers\/([a-zA-Z0-9_-]{1,128})\/actions$/.exec(a.path)?.[1];
      if (!scope || scope !== a.scope || !id || a.options.method !== 'POST') return;
      const {version,key,body} = a.options;
      const action = (body as {action?:string} | undefined)?.action;
      if (!action || !actions.has(action) || Object.keys(body as object).length !== 1) return;
      try { storage().setItem(slot, JSON.stringify({id, action, version, key, time:Date.now()})); }
      catch { /* Keep in-memory retry available. */ }
    },
    finish(a: Attempt) {
      try {
        if (scope === a.scope && restore()?.options.key === a.options.key) storage().removeItem(slot);
      } catch { /* Best effort in restricted browsers. */ }
    },
  };
}