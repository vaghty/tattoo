"use client";
import { useCallback, useEffect, useRef, useState } from 'react';
import type { ShopClient, ShopClients } from '@/lib/api/contract';
import type { ProviderContext } from './shell';
import { RequestState } from '@/components/ui/request-state';

export function ClientPicker({ api, value, onChange }: { api: ProviderContext['api']; value: string; onChange: (id: string) => void }) {
  const [query, setQuery] = useState(''), [page, setPage] = useState<ShopClients>({ items: [], next_cursor: '' });
  const [selected, setSelected] = useState<ShopClient | null>(null), [loading, setLoading] = useState(true), [error, setError] = useState<Error | null>(null);
  const [selection, setSelection] = useState<{ id: string; loading: boolean; error: Error | null }>({ id: '', loading: false, error: null });
  const read = useRef<AbortController | null>(null), selectionRead = useRef<AbortController | null>(null), failedCursor = useRef('');
  const load = useCallback(async (cursor = '') => {
    read.current?.abort(); const controller = new AbortController(); read.current = controller;
    setLoading(true); setError(null); failedCursor.current = cursor;
    try {
      const params = new URLSearchParams({ q: query, archived: 'active', cursor });
      const next = await api.call<ShopClients>('/v1/provider/clients?' + params, { fresh: true, signal: controller.signal });
      if (!controller.signal.aborted) setPage(old => ({ ...next, items: cursor ? [...old.items, ...next.items.filter(c => !old.items.some(item => item.id === c.id))] : next.items }));
    } catch (e) { if (!controller.signal.aborted && e instanceof Error && e.name !== 'AbortError') setError(e); }
    finally { if (read.current === controller) setLoading(false); }
  }, [api, query]);
  useEffect(() => {
    read.current?.abort(); read.current = null; setPage({ items: [], next_cursor: '' }); setLoading(true); setError(null);
    const timer = setTimeout(() => { void load(); }, 250);
    return () => { clearTimeout(timer); read.current?.abort(); read.current = null; };
  }, [load]);
  const loadSelection = useCallback(async () => {
    selectionRead.current?.abort(); const controller = new AbortController(); selectionRead.current = controller;
    setSelected(null); setSelection({ id: value, loading: true, error: null });
    try {
      const result = await api.call<ShopClients>('/v1/provider/clients?' + new URLSearchParams({ client_id: value, archived: 'active' }), { fresh: true, signal: controller.signal });
      if (controller.signal.aborted) return;
      const client = result.items.find(c => c.id === value && !c.archived);
      setSelected(client ?? null);
      setSelection({ id: value, loading: false, error: client ? null : new Error('این مشتری برای نوبت تازه در دسترس نیست؛ مشتری دیگری انتخاب کن.') });
    } catch (e) {
      if (!controller.signal.aborted) setSelection({ id: value, loading: false, error: e instanceof Error && e.name !== 'AbortError' ? e : new Error('خواندن مشتری انتخاب‌شده انجام نشد؛ دوباره تلاش کن.') });
    }
  }, [api, value]);
  useEffect(() => {
    const existing = page.items.find(c => c.id === value && !c.archived);
    if (!value || existing) { setSelected(existing ?? null); setSelection({ id: value, loading: false, error: null }); }
    else void loadSelection();
    return () => { selectionRead.current?.abort(); selectionRead.current = null; };
  }, [loadSelection, value]); // A search result change must not clear selected-ID failures.
  const options = page.items.filter(c => !c.archived);
  if (selected && selected.id === value && !selected.archived && !options.some(c => c.id === value)) options.unshift(selected);
  const selectedState = selection.id === value ? selection : null;
  return <><label>جست‌وجوی مشتری<input type="search" maxLength={100} value={query} onChange={e => { read.current?.abort(); read.current = null; setPage({ items: [], next_cursor: '' }); setLoading(true); setQuery(e.target.value); }} placeholder="نام یا شمارهٔ کامل موبایل"/></label>
    <small className="field-note">جست‌وجو در همهٔ مشتری‌های فعال؛ شمارهٔ موبایل باید کامل باشد.</small>
    <RequestState error={error} retry={() => void load(failedCursor.current)}/>
    <RequestState error={selectedState?.error} retry={() => void loadSelection()}/>
    {selectedState?.loading ? <p role="status">در حال خواندن مشتری انتخاب‌شده…</p> : null}
    <label>مشتری<select required value={value} aria-busy={loading || !!selectedState?.loading} onChange={e => { onChange(e.target.value); setSelected(options.find(c => c.id === e.target.value) ?? null); }}><option value="">{loading ? 'در حال خواندن مشتری‌ها…' : 'انتخاب مشتری'}</option>{options.map(c => <option key={c.id} value={c.id}>{c.name} — {c.phone}</option>)}</select></label>
    {!loading && !error && !page.items.length ? <p role="status">مشتری فعالی با این جست‌وجو پیدا نشد.</p> : null}
    {page.next_cursor ? <button type="button" className="text-action" disabled={loading} onClick={() => void load(page.next_cursor)}>بارگذاری مشتری‌های بیشتر</button> : null}
  </>;
}
