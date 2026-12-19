"use client";

import { useEffect, useRef, useState } from 'react';
import { MapPin, Search } from 'lucide-react';
import { CustomerShell } from '@/components/customer-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { LoadingLayer } from '@/components/ui/loading';
import { createClient, RequestError } from '@/lib/api/client';
import { browserDirectory, directoryTTL, type DirectoryCard } from '@/lib/api/public-directory-cache';
import { createRefreshGate } from '@/lib/api/visible-refresh';
import { siteOnline, reachabilityEvent } from '@/lib/browser-request';
import { CachedDirectoryCard } from './cached-directory';
import type { DiscoveryEntry } from '@/lib/api/contract';
import { money } from '@/lib/money-format';
import './discover.css';

const PAGE_SIZE = 20;

export function Discover() {
  const [api] = useState(createClient);
  const read = useRef<AbortController | null>(null);
  const [results, setResults] = useState<{query:string; items:DiscoveryEntry[]; cursor:string} | null>(null);
  const [requested, setRequested] = useState({query:'', cursor:''});
  const restoreY = useRef<number | null>(null);
  const title = useRef<HTMLHeadingElement>(null);
  const [neighborhood, setNeighborhood] = useState('');
  const [error, setError] = useState<Error | null>(null);
  const applied = requested.query;
  const matching = results?.query === applied;
  const items = results && (matching || error) ? results.items : [];
  const cursor = matching ? results.cursor : '';
  const [loading, setLoading] = useState(true);
  const [preview,setPreview]=useState<{at:number;cards:DirectoryCard[]}|null>(null);
  const defaultPage=useRef(true);
  useEffect(()=>{if(!preview)return;const t=setTimeout(()=>setPreview(null),Math.max(1,preview.at+directoryTTL-Date.now()));return()=>clearTimeout(t)},[preview]);

  useEffect(() => {
    if (!matching || restoreY.current === null || loading || error) return;
    window.scrollTo({top:restoreY.current, behavior:'instant'});
    restoreY.current = null;
  }, [results, matching, loading, error]);

  async function load(next: string, query: string, silent=false) {
    if(silent&&read.current)return;
    if (next && (results?.query !== query || results.cursor !== next)) return;
    const directory=browserDirectory();defaultPage.current=!next&&!query;
    if(!silent)setPreview(!next&&!query?directory.read():null);
    read.current?.abort();
    const controller = new AbortController();
    read.current = controller;
    if(!silent){setLoading(true);setError(null)}
    setRequested({query, cursor:next});
    try {
      const params = new URLSearchParams({ cursor: next, neighborhood: query });
      const path='/v1/public/businesses?'+params;
      const rows=await api.request<DiscoveryEntry[]>(path,{signal:controller.signal});
      if (controller.signal.aborted || read.current !== controller) return;
      directory.save(path,rows);setPreview(null);
      setResults(old => {
        if (next && (old?.query !== query || old.cursor !== next)) return old;
        const byId = new Map((next && old ? old.items : []).map(item => [item.id, item]));
        for (const row of rows) byId.set(row.id, row);
        const cursor = rows.length === PAGE_SIZE ? rows[rows.length - 1].id : '';
        return {query, items:[...byId.values()], cursor:cursor === next ? '' : cursor};
      });
      setError(null);
    } catch (cause) {
      if(!controller.signal.aborted&&cause instanceof Error){
       if(cause instanceof RequestError&&cause.status!==0){setPreview(null);if([401,403,404,410].includes(cause.status)){if(!query&&!next)directory.remove();setResults(null);setRequested({query,cursor:''})}}
       setError(cause);
      }
    } finally {
      if(read.current===controller){read.current=null;setLoading(false)}
    }
  }

  function search(query: string) {
    const url = new URL(window.location.href);
    query = query.trim();
    if (query) url.searchParams.set('neighborhood', query);
    else url.searchParams.delete('neighborhood');
    restoreY.current = null;
    window.history.replaceState({...history.state, discoveryY:window.scrollY}, '');
    window.history.pushState(null, '', url.pathname + url.search);
    setNeighborhood(query);
    void load('', query);
  }

  useEffect(() => {
    const restore = () => {
      const query = new URLSearchParams(window.location.search).get('neighborhood') ?? '';
      const y = window.history.state?.discoveryY;
      restoreY.current = Number.isFinite(y) && y >= 0 ? y : null;
      setNeighborhood(query);
      void load('', query);
    };
    restore();
    const gate=createRefreshGate(()=>load('','',true),()=>defaultPage.current&&!document.hidden&&siteOnline());
    const refresh=()=>gate.schedule(),timer=setInterval(refresh,90_000);
    document.addEventListener('visibilitychange',refresh);window.addEventListener('online',refresh);window.addEventListener(reachabilityEvent,refresh);
    window.addEventListener('popstate', restore);
    return () => {
      gate.close();clearInterval(timer);document.removeEventListener('visibilitychange',refresh);window.removeEventListener('online',refresh);window.removeEventListener(reachabilityEvent,refresh);
      read.current?.abort();
      api.dispose();
      window.removeEventListener('popstate', restore);
    };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  return <CustomerShell title="کشف">
    <div className="discover">
      <section className="discover-hero" aria-labelledby="discover-title">
        <div className="discover-hero-content">
          <div className="discover-hero-heading">
            <div>
              <h2 id="discover-title">وقت خوب، نزدیک تو</h2>
              <p>سالن یا استودیوی دلخواهت را پیدا کن.</p>
            </div>
          </div>
          <form className="discover-query" role="search" onSubmit={event => {
            event.preventDefault();
            search(neighborhood);
          }}>
            <label htmlFor="discover-neighborhood">شهر و محله</label>
            <div className="discover-query-field">
              <MapPin size={20} aria-hidden="true"/>
              <input id="discover-neighborhood" type="search" value={neighborhood} maxLength={100}
                onChange={event => setNeighborhood(event.target.value)} placeholder="مثلاً تهران، یوسف‌آباد"
                autoComplete="address-level2"/>
            </div>
            <Button type="submit"><Search size={18} aria-hidden="true"/>جست‌وجو</Button>
          </form>
        </div>
      </section>

      <section className="discover-results" aria-labelledby="discover-results-title">
        <div className="discover-results-heading">
          <h2 ref={title} tabIndex={-1} id="discover-results-title">{applied ? 'نتایج جست‌وجو' : 'سالن‌ها و استودیوها'}</h2>
          {applied ? <button type="button" className="discover-filter" onClick={() => search('')}
            aria-label={'حذف فیلتر ' + applied}><MapPin size={15} aria-hidden="true"/><bdi>{applied}</bdi><span aria-hidden="true">×</span></button> : null}
        </div>
        <RequestState error={error} retry={() => {
          title.current?.focus({preventScroll:true});
          void load(requested.cursor, applied);
        }}/>
        {error && items.length ? <p className="discover-refresh-note" role="status">
          {requested.cursor ? 'ادامهٔ فهرست دریافت نشد.' : <>جست‌وجوی تازه دریافت نشد. نتایج قبلی برای <bdi>{results?.query || 'همهٔ محله‌ها'}</bdi> نمایش داده می‌شود.</>}
        </p> : null}
        {preview&&!items.length&&<div aria-label="فهرست عمومی ذخیره‌شده"><p role="status">فهرست آخرین دریافت · <time dateTime={new Date(preview.at).toISOString()}>{new Date(preview.at).toLocaleString('fa-IR',{timeZone:'Asia/Tehran'})}</time>. برای قیمت و رزرو به اتصال نیاز است.</p><div className="discovery-list">{preview.cards.map(card=><CachedDirectoryCard key={card.username} card={card}/>)}</div></div>}
        {loading && !items.length && !preview ? <Skeleton label="در حال جست‌وجو…"/> :
          <LoadingLayer pending={loading}>
            <div className="discovery-list" aria-busy={loading} onClick={event => {
              if (event.target instanceof Element && event.target.closest('a')) {
                window.history.replaceState({...history.state, discoveryY:window.scrollY}, '');
              }
            }}>
              {items.map(workspace => <DiscoveryCard key={workspace.id} workspace={workspace}/>)}
            </div>
          </LoadingLayer>}
        {!loading && !error && !items.length && !preview ? <div className="discover-empty">
          <span><Search size={24} aria-hidden="true"/></span>
          <h3>{applied ? 'نتیجه‌ای برای این جست‌وجو پیدا نشد' : 'هنوز صفحه‌ای منتشر نشده'}</h3>
          {applied ? <Button variant="outline" onClick={() => search('')}>همهٔ کسب‌وکارها</Button> : null}
        </div> : null}
        {cursor && !error ? <div className="discover-more"><Button variant="outline" loading={loading}
          loadingLabel="در حال دریافت نتایج…" onClick={() => void load(cursor, applied)}>نمایش بیشتر</Button></div> : null}
      </section>
    </div>
  </CustomerShell>;
}

function DiscoveryCard({ workspace }: { workspace: DiscoveryEntry }) {
  const { name, neighborhood, services } = workspace.document;
  const avatar = workspace.avatar_media_id;
  const [failedAvatar, setFailedAvatar] = useState('');
  const showAvatar = avatar && avatar !== failedAvatar && /^img_[0-9A-HJKMNP-TV-Z]{26}$/.test(avatar);
  const available = services.filter(service => !service.archived);
  const studio = workspace.business_type === 'tattoo';
  const preview = studio ? undefined : available[0];
  return <a className="discover-card" href={'/business/@' + encodeURIComponent(workspace.username)}>
    <div className="discover-card-header">
      <span className="discover-card-initial" aria-hidden="true">
        {showAvatar ? <img src={'/v1/public/media/' + avatar} alt="" width={52} height={52} loading="lazy"
          decoding="async" fetchPriority="low" onError={() => setFailedAvatar(avatar)}/> : name.slice(0, 1) || workspace.username.slice(0, 1)}
      </span>
      <div className="discover-card-copy">
        <h3>{name}</h3>
        {neighborhood ? <p><MapPin size={14} aria-hidden="true"/>{neighborhood}</p> : null}
      </div>
      <span className="discover-card-arrow"><span aria-hidden="true">←</span></span>
    </div>
    <div className="discover-card-details">
      {preview ? <div className="discover-service-preview">
        <div><span>{preview.name}</span><small>{preview.duration_minutes.toLocaleString('fa-IR')} دقیقه</small></div>
        <strong>{preview.price_rial == null ? 'قیمت با هماهنگی' : money(preview.price_rial)}</strong>
      </div> : null}
      <span className="discover-service-count">{studio ? 'نمونه‌کار و مشاورهٔ تتو' : available.length ? available.length.toLocaleString('fa-IR') + ' خدمت' : 'خدمات هنوز منتشر نشده‌اند'}</span>
    </div>
  </a>;
}
