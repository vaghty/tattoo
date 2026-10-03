// Memory only. One instance per mounted realm; never persisted or shared by SSR.
export function createReadCache(now = Date.now, limit = 64) {
  const entries = new Map<string, { value: unknown; expires: number }>();
  const pending = new Map<string, Promise<unknown>>();
  let generation = 0;
  const copy = <T>(value: T): T => structuredClone(value);
  function clear() { generation++; entries.clear(); pending.clear(); }
  function peek<T>(key: string): T | null {
    const entry = entries.get(key);
    return entry && entry.expires > now() ? copy(entry.value as T) : null;
  }
  function put<T>(key: string, value: T, ttl = 30_000) {
    entries.delete(key);
    entries.set(key, { value: copy(value), expires: now() + ttl });
    while (entries.size > limit) entries.delete(entries.keys().next().value!);
  }
  async function read<T>(key: string, load: () => Promise<T>, fresh = false): Promise<T> {
    if (!fresh) { const value = peek<T>(key); if (value !== null) return value; }
    const existing = pending.get(key);
    if (existing) return copy(await existing as T);
    const ownGeneration = generation;
    const work = load().then(value => {
      if (generation !== ownGeneration) throw new DOMException('Session or data changed', 'AbortError');
      put(key, value);
      return value;
    });
    pending.set(key, work);
    try { return copy(await work); }
    finally { if (pending.get(key) === work) pending.delete(key); }
  }
  return { read, peek, put, clear };
}
