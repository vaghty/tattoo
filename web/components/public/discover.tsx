"use client";
import { useEffect, useRef, useState } from 'react';
import { Search, MapPin, ArrowLeft, Scissors, X } from 'lucide-react';
import { CustomerShell } from '@/components/customer-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { LoadingLayer } from '@/components/ui/loading';
import { createClient } from '@/lib/api/client';
import type { Workspace } from '@/lib/api/contract';
import { money } from '@/lib/format';
import './discover.css';
export function Discover(){
 const [api]=useState(createClient),read=useRef<AbortController|null>(null);
 const [items,setItems]=useState<Workspace[]>([]),[neighborhood,setNeighborhood]=useState(''),[applied,setApplied]=useState(''),[cursor,setCursor]=useState(''),[error,setError]=useState<Error|null>(null),[loading,setLoading]=useState(true);
 async function load(next='',query=neighborhood){
  read.current?.abort();const controller=new AbortController();read.current=controller;setLoading(true);setError(null);if(!next)setApplied(query);
  try{const rows=await api.request<Workspace[]>('/v1/public/businesses?cursor='+encodeURIComponent(next)+'&neighborhood='+encodeURIComponent(query),{signal:controller.signal});
   if(controller.signal.aborted)return;
   setItems(old=>next?[...old,...rows.filter(row=>!old.some(item=>item.id===row.id))]:rows);setApplied(query);setCursor(rows.length===20?rows.at(-1)!.id:'');
  }catch(e){if(!controller.signal.aborted&&e instanceof Error)setError(e)}finally{if(read.current===controller)setLoading(false)}
 }
 function search(query:string){
  const url=new URL(window.location.href);query=query.trim();
  if(query)url.searchParams.set('neighborhood',query);else url.searchParams.delete('neighborhood');
  window.history.pushState(null,'',url.pathname+url.search);setNeighborhood(query);void load('',query);
 }
 useEffect(()=>{const restore=()=>{const query=new URLSearchParams(window.location.search).get('neighborhood')??'';setNeighborhood(query);void load('',query)};restore();window.addEventListener('popstate',restore);return()=>{read.current?.abort();api.dispose();window.removeEventListener('popstate',restore)}},[]); // eslint-disable-line react-hooks/exhaustive-deps
 return <CustomerShell title="آرایشگاه‌ها"><section className="discover-heading"><span className="discover-symbol" aria-hidden="true"><Scissors size={24}/></span><h2>وقت خوب، نزدیک تو</h2><p>آرایشگاه را پیدا کن، خدماتش را ببین و زمانت را انتخاب کن.</p></section><form className="discover-search" onSubmit={e=>{e.preventDefault();search(neighborhood)}}><label>شهر و محله<input type="search" value={neighborhood} maxLength={100} onChange={e=>setNeighborhood(e.target.value)} placeholder="مثلاً تهران، یوسف‌آباد" autoComplete="address-level2"/></label><Button loading={loading} loadingLabel="در حال جست‌وجو…"><Search size={18}/>جست‌وجو</Button></form>{applied?<div className="discover-filter"><button onClick={()=>search('')} aria-label={'حذف فیلتر '+applied}><MapPin size={14}/>{applied}<X size={14}/></button></div>:null}<RequestState error={error} retry={()=>void load('',applied)}/>
 {error&&items.length?<p className="discover-refresh-note" role="status">نتایج قبلی نمایش داده می‌شوند؛ جست‌وجوی تازه دریافت نشد.</p>:null}
 {loading&&!items.length?<Skeleton label="در حال جست‌وجو…"/>:<LoadingLayer pending={loading}><div className="discovery-list" aria-busy={loading}>{items.map(workspace=>{const services=workspace.document.services.filter(service=>!service.archived);return <a key={workspace.id} href={`/business/@${workspace.username}`}><span className="person-initial">{workspace.document.name.slice(0,1)}</span><div className="discover-card-copy"><h2>{workspace.document.name}</h2>{workspace.document.neighborhood?<p><MapPin size={14}/>{workspace.document.neighborhood}</p>:null}<small>{services.length.toLocaleString('fa-IR')} خدمت</small>{services.length?<div className="discover-service-preview"><span>{services[0].name}</span><strong>{money(services[0].price_rial)}</strong></div>:null}</div><ArrowLeft size={18} aria-hidden="true"/></a>})}</div></LoadingLayer>}
 {!loading&&!error&&!items.length?<div className="empty-workspace"><Search size={32}/><h2>{applied?'آرایشگاهی با این جست‌وجو پیدا نشد':'هنوز آرایشگاهی منتشر نشده'}</h2><p>{applied?'نام محله را تغییر بده یا همهٔ آرایشگاه‌ها را ببین.':'پس از انتشار صفحهٔ آرایشگاه‌ها، می‌توانی خدمات و وقت‌هایشان را اینجا ببینی.'}</p>{applied?<Button variant="outline" onClick={()=>search('')}>همهٔ آرایشگاه‌ها</Button>:null}</div>:null}
 {cursor?<Button variant="outline" loading={loading} onClick={()=>void load(cursor,applied)}>نمایش بیشتر</Button>:null}</CustomerShell>;
}
