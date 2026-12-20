import { copyJSON } from '../browser-request.ts';
// Memory only. One instance per mounted realm; never persisted or shared by SSR.
export function createReadCache(now = Date.now, limit = 64) {
  const entries = new Map<string, { value: unknown; expires: number }>();
  const pending = new Map<string, Promise<unknown>>();
  function clear() { entries.clear(); pending.clear(); }
  // The list and all filtered pages share a mutation boundary. Matching the
  // exact path keeps similarly named resources and other realms independent.
  function invalidateList(path: string) {
    for (const map of [entries, pending]) {
      for (const key of map.keys()) {
        if (key === path || key.startsWith(path + '?')) map.delete(key);
      }
    }
  }
  function peek<T>(key: string): T | null {
    const entry = entries.get(key);
    return entry && entry.expires > now() ? copyJSON(entry.value as T) : null;
  }
  function put<T>(key: string, value: T, ttl = 30_000) {
    // An authoritative update supersedes earlier loads of this key only.
    pending.delete(key);
    entries.delete(key);
    entries.set(key, { value: copyJSON(value), expires: now() + ttl });
    while (entries.size > limit) entries.delete(entries.keys().next().value!);
  }
  async function read<T>(key: string, load: () => Promise<T>, fresh = false): Promise<T> {
    if (!fresh) { const value = peek<T>(key); if (value !== null) return value; }
    const existing = pending.get(key);
    if (existing) return copyJSON(await existing as T);
    const work: Promise<T> = load().then(value => {
      if (pending.get(key) !== work) throw new DOMException('Session or data changed', 'AbortError');
      put(key, value);
      return value;
    });
    pending.set(key, work);
    try { return await work; }
    finally { if (pending.get(key) === work) pending.delete(key); }
  }
  return { read, peek, put, clear, invalidateList };
}
