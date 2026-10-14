"use client";
import { useEffect, useRef, useState } from 'react';
import { Search, MapPin, ArrowLeft, Scissors } from 'lucide-react';
import { CustomerShell } from '@/components/customer-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { LoadingLayer } from '@/components/ui/loading';
import { createClient } from '@/lib/api/client';
import type { Workspace } from '@/lib/api/contract';
export function Discover(){
 const api=useRef(createClient()),read=useRef<AbortController|null>(null);
 const [items,setItems]=useState<Workspace[]>([]),[neighborhood,setNeighborhood]=useState(''),[applied,setApplied]=useState(''),[cursor,setCursor]=useState(''),[hasMore,setHasMore]=useState(false),[error,setError]=useState<Error|null>(null),[loading,setLoading]=useState(true);
 async function load(next='',query=neighborhood){
  read.current?.abort();const controller=new AbortController();read.current=controller;setLoading(true);setError(null);
  try{const rows=await api.current.request<Workspace[]>('/v1/public/businesses?cursor='+encodeURIComponent(next)+'&neighborhood='+encodeURIComponent(query),{signal:controller.signal});
   if(controller.signal.aborted)return;
   setItems(old=>next?[...old,...rows.filter(row=>!old.some(item=>item.id===row.id))]:rows);setApplied(query);setCursor(rows.at(-1)?.id??'');setHasMore(rows.length===20);
  }catch(e){if(!controller.signal.aborted&&e instanceof Error&&e.name!=='AbortError')setError(e)}finally{if(read.current===controller)setLoading(false)}
 }
 useEffect(()=>{void load('','');const client=api.current;return()=>{read.current?.abort();client.dispose()}},[]); // eslint-disable-line react-hooks/exhaustive-deps
 return <CustomerShell title="آرایشگاه‌ها"><section className="discover-heading"><h2>وقت خوب، نزدیک تو</h2><p>آرایشگاه را پیدا کن، خدماتش را ببین و زمانت را انتخاب کن.</p></section><form className="discover-search" onSubmit={e=>{e.preventDefault();void load()}}><label>شهر و محله<input type="search" value={neighborhood} maxLength={100} onChange={e=>setNeighborhood(e.target.value)} placeholder="مثلاً تهران، یوسف‌آباد" autoComplete="address-level2"/></label><Button loading={loading} disabled={loading}><Search size={18}/>جست‌وجو</Button></form><RequestState error={error} retry={()=>void load()}/>
 {loading&&!items.length?<Skeleton label="در حال جست‌وجو…"/>:<LoadingLayer pending={loading}><div className="discovery-list">{items.map(workspace=><a key={workspace.id} href={workspace.username?`/business/@${workspace.username}`:`/business/?id=${encodeURIComponent(workspace.id)}`}><span className="person-initial">{workspace.document.name.slice(0,1)}</span><div><h2>{workspace.document.name}</h2><p><MapPin size={14}/>{workspace.document.neighborhood}</p><small><Scissors size={14}/>{workspace.document.services.filter(service=>!service.archived).length.toLocaleString('fa-IR')} خدمت</small></div><ArrowLeft size={18}/></a>)}</div></LoadingLayer>}
 {!loading&&!error&&!items.length?<div className="empty-workspace"><Search size={32}/><h2>{applied?'آرایشگاهی با این جست‌وجو پیدا نشد':'هنوز آرایشگاهی منتشر نشده'}</h2><p>{applied?'نام محله را تغییر بده یا همهٔ آرایشگاه‌ها را ببین.':'پس از انتشار صفحهٔ آرایشگاه‌ها، می‌توانی خدمات و وقت‌هایشان را اینجا ببینی.'}</p>{applied?<Button variant="outline" onClick={()=>{setNeighborhood('');void load('','')}}>همهٔ آرایشگاه‌ها</Button>:null}</div>:null}
 {hasMore?<Button variant="outline" loading={loading} disabled={loading} onClick={()=>void load(cursor,applied)}>نمایش بیشتر</Button>:null}</CustomerShell>;
}
