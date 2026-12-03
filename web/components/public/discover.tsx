"use client";

import { useEffect, useRef, useState } from 'react';
import { ArrowLeft, Clock, MapPin, Scissors, Search, X } from 'lucide-react';
import { CustomerShell } from '@/components/customer-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { LoadingLayer } from '@/components/ui/loading';
import { createClient } from '@/lib/api/client';
import type { Workspace } from '@/lib/api/contract';
import { money } from '@/lib/format';
import './discover.css';

const PAGE_SIZE = 20;

export function Discover() {
  const [api] = useState(createClient);
  const read = useRef<AbortController | null>(null);
  const [items, setItems] = useState<Workspace[]>([]);
  const [neighborhood, setNeighborhood] = useState('');
  const [applied, setApplied] = useState('');
  const [cursor, setCursor] = useState('');
  const [error, setError] = useState<Error | null>(null);
  const [loading, setLoading] = useState(true);

  async function load(next: string, query: string) {
    read.current?.abort();
    const controller = new AbortController();
    read.current = controller;
    setLoading(true);
    setError(null);
    if (!next) {
      setApplied(query);
      setCursor('');
    }
    try {
      const params = new URLSearchParams({ cursor: next, neighborhood: query });
      const rows = await api.request<Workspace[]>('/v1/public/businesses?' + params, { signal: controller.signal });
      if (controller.signal.aborted) return;
      setItems(old => next ? [...old, ...rows.filter(row => !old.some(item => item.id === row.id))] : rows);
      setApplied(query);
      setCursor(rows.length === PAGE_SIZE ? rows[rows.length - 1].id : '');
    } catch (cause) {
      if (!controller.signal.aborted && cause instanceof Error) setError(cause);
    } finally {
      if (read.current === controller) setLoading(false);
    }
  }

  function search(query: string) {
    const url = new URL(window.location.href);
    query = query.trim();
    if (query) url.searchParams.set('neighborhood', query);
    else url.searchParams.delete('neighborhood');
    window.history.pushState(null, '', url.pathname + url.search);
    setNeighborhood(query);
    void load('', query);
  }

  useEffect(() => {
    const restore = () => {
      const query = new URLSearchParams(window.location.search).get('neighborhood') ?? '';
      setNeighborhood(query);
      void load('', query);
    };
    restore();
    window.addEventListener('popstate', restore);
    return () => {
      read.current?.abort();
      api.dispose();
      window.removeEventListener('popstate', restore);
    };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  return <CustomerShell title="آرایشگاه‌ها">
    <div className="discover">
      <section className="discover-hero" aria-labelledby="discover-title">
        <div className="discover-hero-content">
          <div className="discover-hero-heading">
            <span className="discover-hero-icon" aria-hidden="true"><Search size={22}/></span>
            <div>
              <h2 id="discover-title">وقت خوب، نزدیک تو</h2>
              <p>آرایشگاه‌های اطرافت را پیدا کن و آنلاین نوبت بگیر.</p>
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
          <h2 id="discover-results-title">{applied ? 'نتایج جست‌وجو' : 'آرایشگاه‌ها را ببین'}</h2>
          {applied ? <button type="button" className="discover-filter" onClick={() => search('')}
            aria-label={'حذف فیلتر ' + applied}><MapPin size={15} aria-hidden="true"/><bdi>{applied}</bdi><X size={15} aria-hidden="true"/></button> : null}
        </div>
        <RequestState error={error} retry={() => void load('', applied)}/>
        {error && items.length ? <p className="discover-refresh-note" role="status">نتایج قبلی نمایش داده می‌شوند؛ جست‌وجوی تازه دریافت نشد.</p> : null}
        {loading && !items.length ? <Skeleton label="در حال جست‌وجو…"/> :
          <LoadingLayer pending={loading}>
            <div className="discovery-list" aria-busy={loading}>
              {items.map(workspace => <DiscoveryCard key={workspace.id} workspace={workspace}/>)}
            </div>
          </LoadingLayer>}
        {!loading && !error && !items.length ? <div className="discover-empty">
          <span><Search size={24} aria-hidden="true"/></span>
          <h3>{applied ? 'آرایشگاهی با این جست‌وجو پیدا نشد' : 'هنوز آرایشگاهی منتشر نشده'}</h3>
          {applied ? <Button variant="outline" onClick={() => search('')}>همهٔ آرایشگاه‌ها</Button> : null}
        </div> : null}
        {cursor ? <div className="discover-more"><Button variant="outline" loading={loading}
          loadingLabel="در حال دریافت آرایشگاه‌ها…" onClick={() => void load(cursor, applied)}>نمایش بیشتر</Button></div> : null}
      </section>
    </div>
  </CustomerShell>;
}

function DiscoveryCard({ workspace }: { workspace: Workspace }) {
  const { name, neighborhood, services } = workspace.document;
  const available = services.filter(service => !service.archived);
  const preview = available[0];
  return <a className="discover-card" href={'/business/@' + encodeURIComponent(workspace.username)}>
    <div className="discover-card-header">
      <span className="discover-card-initial" aria-hidden="true">{name.slice(0, 1) || <Scissors size={23}/>}</span>
      <div className="discover-card-copy">
        <h3>{name}</h3>
        {neighborhood ? <p><MapPin size={14} aria-hidden="true"/>{neighborhood}</p> : null}
      </div>
      <span className="discover-card-arrow"><ArrowLeft size={18} aria-hidden="true"/></span>
    </div>
    <div className="discover-card-details">
      {preview ? <div className="discover-service-preview">
        <div><span>{preview.name}</span><small><Clock size={13} aria-hidden="true"/>{preview.duration_minutes.toLocaleString('fa-IR')} دقیقه</small></div>
        <strong>{money(preview.price_rial)}</strong>
      </div> : null}
      <span className="discover-service-count">{available.length ? available.length.toLocaleString('fa-IR') + ' خدمت' : 'خدمات هنوز منتشر نشده‌اند'}</span>
    </div>
  </a>;
}
