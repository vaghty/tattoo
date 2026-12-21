// Tab-local editing only. Account and workspace keys include the base revision.
const ttl = 24 * 60 * 60 * 1000;
const limit = 128 * 1024;
type Check = (value: unknown) => boolean;
const string: Check = v => typeof v === 'string';
const bool: Check = v => typeof v === 'boolean';
const integer: Check = v => Number.isSafeInteger(v);
const list = (check: Check): Check => v => Array.isArray(v) && v.every(check);
const optional = (check: Check): Check => v => v === undefined || check(v);
function record(fields: Record<string, Check>): Check {
 return value => {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false;
  const row = value as Record<string, unknown>;
  return Object.keys(row).every(key => Object.hasOwn(fields,key)) &&
   Object.entries(fields).every(([key, check]) => check(row[key]));
 };
}
const service = record({
 id:string, name:string, price_rial:string, duration_minutes:integer,
 deposit_percent:integer, archived:bool, approval_required:optional(bool)
});
const intervals = list(record({start:string,end:string}));
const questions = list(record({
 id:string, label:string, required:bool, choices:optional(list(string)),
 kind:v => v === 'short' || v === 'long' || v === 'choice'
}));
const shop = record({
 name:string, owner_name:string, address:string, neighborhood:string, bio:optional(string),
 services:list(service), week:list(record({day:integer,intervals})),
 exceptions:list(record({date:string,intervals})), custom_requests_enabled:optional(bool),
 studio_form:optional(record({version:integer,confirmed:bool,questions}))
});
const studio = record({doc:shop,questions,pending:optional(record({
 key:v=>typeof v==='string' && /^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i.test(v),
 at:integer
}))});
const enrollment=record({
 name:v=>typeof v==='string' && v.length<=100,
 business_type:v=>v===''||v==='tattoo'||v==='salon'
});
function allowed(key:string, value:unknown) {
 if (/^enroll:[^:]+:\d+$/.test(key))return enrollment(value);
 if (/^(customer|provider):name:[^:]+:\d+$/.test(key) || /^username:[^:]+:[^:]*:\d+$/.test(key)) return string(value);
 if (/^studio:[^:]+:[^:]*:\d+$/.test(key)) return studio(value);
 if (/^setup:[^:]+:[^:]*:\d+$/.test(key)) return shop(value);
 return /^setup:[^:]+:[^:]*:\d+:[^:]+$/.test(key) && service(value);
}

export function readDraft<T>(key:string, fallback:T):T {
 try {
  const raw = sessionStorage.getItem('draft:'+key);
  if (!raw) return fallback;
  const entry = raw.length <= limit && JSON.parse(raw);
  const age = Date.now() - entry.at;
  if (Object.keys(entry).length === 4 && entry.schema === 1 && entry.key === key && Number.isSafeInteger(entry.at) &&
      age >= 0 && age < ttl && allowed(key,entry.value)) return entry.value;
 } catch { /* Corrupt data and unavailable storage both fall back to server state. */ }
 writeDraft(key);
 return fallback;
}

export function writeDraft(key:string, value?:unknown) {
 const slot = 'draft:'+key;
 try {
  if (value === undefined) { sessionStorage.removeItem(slot); return true; }
  if (allowed(key,value)) {
   const raw = JSON.stringify({schema:1,key,at:Date.now(),value});
   if (raw.length <= limit) { sessionStorage.setItem(slot,raw); return true; }
  }
 } catch { /* Keep current edits in React and avoid restoring a stale copy. */ }
 try { sessionStorage.removeItem(slot); } catch { /* Storage denied. */ }
 return false;
}
