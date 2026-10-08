"use client";
import { useEffect, useRef, useState } from 'react';
import { AppShell } from '@/components/app-shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { createClient } from '@/lib/api/client';
import type { Workspace } from '@/lib/api/contract';
export function Discover(){
 const api=useRef(createClient()),[items,setItems]=useState<Workspace[]>([]),[neighborhood,setNeighborhood]=useState(''),[cursor,setCursor]=useState(''),[hasMore,setHasMore]=useState(false),[error,setError]=useState<Error|null>(null),[loading,setLoading]=useState(false);
 async function load(next=''){setLoading(true);setError(null);try{const rows=await api.current.request<Workspace[]>('/v1/public/businesses?cursor='+encodeURIComponent(next)+'&neighborhood='+encodeURIComponent(neighborhood));setItems(old=>next?[...old,...rows]:rows);setCursor(rows.at(-1)?.id??'');setHasMore(rows.length===20)}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{setLoading(false)}}
 useEffect(()=>{void load();const c=api.current;return()=>c.dispose()},[]); // eslint-disable-line react-hooks/exhaustive-deps
 return <AppShell title="آرایشگاه‌ها"><form onSubmit={e=>{e.preventDefault();void load()}}><label>شهر و محله<input value={neighborhood} maxLength={100} onChange={e=>setNeighborhood(e.target.value)} placeholder="مثلاً تهران، یوسف‌آباد"/></label><Button disabled={loading}>جست‌وجو</Button></form><RequestState error={error} retry={()=>void load()}/><div className="discovery-list">{items.map(w=><a key={w.id} href={w.username?`/business/@${w.username}`:`/business/?id=${encodeURIComponent(w.id)}`}><span className="person-initial">{w.document.name.slice(0,1)}</span><div><h2>{w.document.name}</h2><p>{w.document.neighborhood}</p></div></a>)}</div>{!loading&&!error&&!items.length?<p>آرایشگاهی برای این محله منتشر نشده است.</p>:null}{loading?(items.length?<p role="status">در حال جست‌وجو…</p>:<Skeleton label="در حال جست‌وجو…"/>):null}{hasMore?<Button variant="outline" disabled={loading} onClick={()=>void load(cursor)}>نمایش بیشتر</Button>:null}</AppShell>;
}
