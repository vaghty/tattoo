"use client";
import { contactQuery } from '@/lib/contact-query';
import { LoadingLayer, LoadingPanel } from '@/components/ui/loading';
import { Skeleton } from '@/components/ui/skeleton';
import { useCallback, useEffect, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import Link from 'next/link';
import { ContactRound, Plus, RefreshCw, Search, Users } from 'lucide-react';
import { ProviderGate, type ProviderContext } from './shell';
import type { ShopClient, ShopClients } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import './management-experience.css';
const ClientEditor = dynamic(() => import('./client-editor').then(m => m.ClientEditor), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌کردن فرم مشتری…"/> });
const ClientDetail = dynamic(() => import('./client-detail').then(m => m.ClientDetail), { ssr: false, loading: () => <LoadingPanel label="در حال باز کردن پروندهٔ مشتری…"/> });
const ContactImport = dynamic(() => import('./contact-import').then(m => m.ContactImport), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌کردن ورود مخاطب‌ها…"/> });
export function ClientsScreen() { return <ProviderGate title="مشتری‌های تو" active="/provider/clients/">{ctx => <Clients ctx={ctx}/>}</ProviderGate>; }
function Clients({ ctx }: { ctx: ProviderContext }) {
  const [list, setList] = useState<ShopClients>({ items: [], next_cursor: '' }), [loading, setLoading] = useState(true), [error, setError] = useState<Error | null>(null);
  const [editing, setEditing] = useState<ShopClient | null>(null), [search, setSearch] = useState(''), [saved, setSaved] = useState(false), [showArchived, setShowArchived] = useState(false);
  const [detailID, setDetailID] = useState<string | null>(null);
  const searchField = useRef<HTMLInputElement>(null);
  const [importing, setImporting] = useState(false);
  const read = useRef<AbortController | null>(null);
  const load = useCallback(async (cursor = '') => {
    if (!ctx.workspace.id) { setLoading(false); return; }
    read.current?.abort(); const controller = new AbortController(); read.current = controller;
    setLoading(true); setError(null);
    const query = new URLSearchParams({ q: contactQuery(search), archived: showArchived ? 'all' : 'active', cursor });
    try {
      const next = await ctx.api.call<ShopClients>('/v1/provider/clients?' + query, { fresh: true, signal: controller.signal });
      if (!controller.signal.aborted) setList(old => ({ items: cursor ? [...old.items, ...next.items.filter(c => !old.items.some(existing => existing.id === c.id))] : next.items, next_cursor: next.next_cursor }));
    } catch (e) { if (!controller.signal.aborted && e instanceof Error && e.name !== 'AbortError') setError(e); }
    finally { if (read.current === controller) setLoading(false); }
  }, [ctx.api, ctx.workspace.id, search, showArchived]);
  useEffect(() => {
    read.current?.abort(); read.current = null; setList({ items: [], next_cursor: '' }); setError(null); setLoading(true);
    const timer = setTimeout(() => { void load(); }, 250);
    return () => { clearTimeout(timer); read.current?.abort(); read.current = null; };
  }, [load]);
  function savedClient() { setEditing(null); setSaved(true); void load(); }
  const visible = list.items.filter(c => showArchived || !c.archived);
  if (!ctx.workspace.id) return <div className="empty-workspace"><Users/><h2>اول مشخصات آرایشگاه را ذخیره کن</h2><Button asChild><Link href="/provider/setup/">تکمیل آرایشگاه</Link></Button></div>;
  return <>
    <section className="client-tools provider-directory-tools" aria-label="مدیریت فهرست مشتری‌ها">
      <label className="client-search">جست‌وجو در همهٔ مشتری‌ها<span className="client-search-field"><Search size={18} aria-hidden="true"/><input ref={searchField} dir="auto" type="search" maxLength={100} value={search} onChange={e => { read.current?.abort(); read.current = null; setList({ items: [], next_cursor: '' }); setLoading(true); setSearch(e.target.value); }} placeholder="نام یا شمارهٔ کامل موبایل"/></span></label>
      <div className="action-row provider-directory-actions">
        <Button onClick={() => { setEditing({ id: '', name: '', phone: '', version: 1, archived: false }); setSaved(false); }}><Plus aria-hidden="true"/>افزودن مشتری</Button>
        <Button variant="outline" onClick={() => setImporting(true)}><ContactRound aria-hidden="true"/>وارد کردن مخاطب‌ها</Button>
      </div>
      <div className="client-tools-filters">
        <label className="toggle-label"><input type="checkbox" checked={showArchived} onChange={e => { read.current?.abort(); read.current = null; setList({ items: [], next_cursor: '' }); setLoading(true); setShowArchived(e.target.checked); }}/>نمایش بایگانی</label>
        <Button size="sm" variant="ghost" disabled={loading} onClick={() => void load()}><RefreshCw aria-hidden="true"/>تازه‌سازی فهرست</Button>
      </div>
    </section>
    <RequestState error={error} retry={() => void load()}/>{saved ? <p role="status" className="saved-banner">مشتری ذخیره شد.</p> : null}
    <LoadingLayer pending={loading && visible.length > 0}><div className="client-list provider-directory-list">{visible.map(c => <article key={c.id}><span className="person-initial">{c.name.slice(0, 1)}</span><div><h2><bdi>{c.name}</bdi>{c.archived ? <span className="quiet-badge">بایگانی</span> : null}</h2><a dir="ltr" href={`tel:${c.phone}`}>{c.phone}</a></div><div className="client-row-actions"><Button variant="outline" onClick={() => setDetailID(c.id)}>پرونده<span className="sr-only"> {c.name}</span></Button>{!c.archived && ctx.workspace.business_type !== 'tattoo' ? <Button asChild><Link href={'/provider/calendar/?book=1&client=' + encodeURIComponent(c.id)}>نوبت</Link></Button> : null}<Button variant="outline" onClick={() => { setEditing(c); setSaved(false); }}>ویرایش<span className="sr-only"> {c.name}</span></Button></div></article>)}</div></LoadingLayer>
    {!loading && !error && !visible.length ? <div className="empty-workspace"><Users size={34}/>{search.trim() ? <p role="status">مشتری‌ای با این جست‌وجو و فیلتر پیدا نشد.</p> : <><h2>{showArchived ? 'اولین مشتری را ثبت کن' : 'مشتری فعالی در فهرست نیست'}</h2><p>مشتری تازه ثبت کن یا نمایش بایگانی را بررسی کن.</p></>}</div> : null}
    {loading && !visible.length ? <Skeleton label="در حال خواندن مشتری‌ها…"/> : null}
    {list.next_cursor ? <Button variant="outline" disabled={loading} onClick={() => void load(list.next_cursor)}>مشتری‌های بیشتر</Button> : null}
    {editing ? <ClientEditor key={editing.id || 'new'} client={editing} api={ctx.api} onClose={() => setEditing(null)} onSaved={savedClient} onRefresh={() => { setEditing(null); void load(); }}/> : null}
    {detailID ? <ClientDetail key={detailID} id={detailID} ctx={ctx} onClose={() => setDetailID(null)} onChanged={() => void load()}/> : null}
    {importing ? <ContactImport ctx={ctx} focusSearch={()=>searchField.current?.focus()} onClose={() => setImporting(false)} onChanged={() => void load()}/> : null}
  </>;
}
