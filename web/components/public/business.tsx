"use client";
import { Skeleton } from '@/components/ui/skeleton';
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { Share2, ArrowRight, Grid3X3, Scissors, MapPin, Clock, Info, ChevronLeft, ChevronRight, Pause, Play } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { createClient } from '@/lib/api/client';
import type { Workspace, MediaFeed, MediaItem } from '@/lib/api/contract';
import { PublicCalendar } from '@/components/calendar/public-calendar';
import { toman } from '@/components/booking/format';
type PublicWorkspace = Workspace & { username?: string };
export function PublicBusiness(){
 const search=useSearchParams(),id=search.get('id')??'';
 const api=useRef(createClient()),cta=useRef<HTMLDivElement>(null);
 const [shop,setShop]=useState<PublicWorkspace|null>(null),[feed,setFeed]=useState<MediaFeed|null>(null),[error,setError]=useState<Error|null>(null),[loading,setLoading]=useState(true),[selected,setSelected]=useState<MediaItem|null>(null),[notice,setNotice]=useState(''),[tab,setTab]=useState('posts'),[sticky,setSticky]=useState(false),[paused,setPaused]=useState(false);
 async function load(){setLoading(true);setError(null);setShop(null);setFeed(null);try{
 const match=decodeURIComponent(window.location.pathname).match(/^\/business\/@([^/]+)\/?$/);
 const w=await api.current.request<PublicWorkspace>(match?'/v1/public/businesses/'+encodeURIComponent(match[1]):'/v1/public/business?id='+encodeURIComponent(id));
 setShop(w);if(w.username)window.history.replaceState(null,'','/business/@'+w.username);
 const f=await api.current.request<MediaFeed>('/v1/public/content?id='+encodeURIComponent(w.id));setFeed(f);setTab(f.items.some(i=>i.kind==='post')?'posts':'services');
 void api.current.request(`/v1/public/business/${encodeURIComponent(w.id)}/view`,{method:'POST'}).catch(()=>{});
 }catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{setLoading(false)}}
 useEffect(()=>{void load();const c=api.current;return()=>c.dispose()},[id]); // eslint-disable-line react-hooks/exhaustive-deps
 useEffect(()=>{if(!cta.current)return;const observer=new IntersectionObserver(([entry])=>setSticky(!entry.isIntersecting));observer.observe(cta.current);return()=>observer.disconnect()},[shop]);
 const stories=feed?.items.filter(i=>i.kind==='story')??[],posts=feed?.items.filter(i=>i.kind==='post')??[];
 useEffect(()=>{setPaused(false)},[selected?.id]);
 useEffect(()=>{if(selected?.kind!=='story'||paused||window.matchMedia('(prefers-reduced-motion: reduce)').matches)return;const timer=setTimeout(()=>{const i=stories.findIndex(s=>s.id===selected.id);setSelected(stories[i+1]??null)},6000);return()=>clearTimeout(timer)},[selected,paused,feed]); // eslint-disable-line react-hooks/exhaustive-deps
 const booking='/booking/?business='+encodeURIComponent(shop?.username??'');
 const services=shop?.document.services.filter(s=>!s.archived)??[];
 return <div className="client-surface"><header className="client-topbar"><Link href="/discover/" className="client-icon" aria-label="آرایشگاه‌ها"><ArrowRight size={21}/></Link><bdi>{shop?.username?'@'+shop.username:'وقتی'}</bdi><button className="client-icon" aria-label="اشتراک صفحه" onClick={async()=>{try{if(navigator.share)await navigator.share({title:shop?.document.name,url:window.location.href});else{await navigator.clipboard.writeText(window.location.href);setNotice('لینک صفحه کپی شد.')}}catch(e){if(!(e instanceof Error&&e.name==='AbortError'))setNotice('لینک را از نوار آدرس کپی کن.')}}}><Share2 size={19}/></button></header>
 <main id="main" className="client-profile"><RequestState error={error} retry={()=>void load()}/>{loading&&!shop?<Skeleton label="در حال خواندن صفحهٔ آرایشگاه…" variant="profile"/>:null}{notice?<p role="status" className="client-notice">{notice}</p>:null}
 {shop?<><section className="client-identity"><div className="client-identity-row"><button className={'client-avatar '+(stories.length?'has-stories':'')} disabled={!stories.length} onClick={()=>setSelected(stories[0])} aria-label={stories.length?'دیدن استوری‌های آرایشگاه':'عکس آرایشگاه'}>{feed?.avatar_media_id?<img src={`/v1/public/media/${feed.avatar_media_id}`} alt="" width={84} height={84} decoding="async"/>:<span>{shop.document.name.slice(0,1)}</span>}</button><div><h1>{shop.document.name}</h1><p>{shop.document.owner_name}</p>{shop.document.neighborhood?<span><MapPin size={13}/>{shop.document.neighborhood}</span>:null}</div></div><p className="client-bio">{shop.document.address}</p><div ref={cta}><Button asChild className="client-book"><a href={booking}>رزرو نوبت<Scissors size={18}/></a></Button></div><p className="client-book-hint">خدمات و زمان دلخواهت را انتخاب کن</p></section>
 {stories.length?<div className="client-stories" aria-label="استوری‌ها">{stories.map((i,index)=><button key={i.id} onClick={()=>setSelected(i)}><span><img src={`/v1/public/media/${i.media_id}`} alt="" width={59} height={59} loading="lazy" decoding="async"/></span><small>{i.caption||`استوری ${(index+1).toLocaleString('fa-IR')}`}</small></button>)}</div>:null}
 <nav className="client-tabs" aria-label="بخش‌های صفحه">{[{id:'posts',label:'نمونه‌کارها',Icon:Grid3X3},{id:'services',label:'خدمات',Icon:Scissors},{id:'info',label:'اطلاعات',Icon:Info}].map(({id,label,Icon})=><button key={id} aria-pressed={tab===id} onClick={()=>setTab(id)}><Icon size={18}/>{label}</button>)}</nav>
 {tab==='posts'?<section aria-label="نمونه‌کارها">{loading&&!feed?<Skeleton variant="grid" label="در حال خواندن نمونه‌کارها…"/>:posts.length?<div className="portfolio-grid">{posts.map(i=><button key={i.id} className="portfolio-item" onClick={()=>setSelected(i)} aria-label={i.caption||'دیدن نمونه‌کار'}><img src={`/v1/public/media/${i.media_id}`} alt={i.caption||'نمونه‌کار آرایشگاه'} loading="lazy" decoding="async"/></button>)}</div>:<div className="client-empty"><Grid3X3/><h2>نمونه‌کارها به‌زودی اینجاست</h2><p>می‌توانی خدمات و زمان‌های قابل رزرو را ببینی.</p><Button variant="outline" onClick={()=>setTab('services')}>دیدن خدمات</Button></div>}</section>:null}
 {tab==='services'?<section className="client-service-list" aria-label="خدمات و قیمت‌ها">{services.map(s=><article key={s.id}><div><h2>{s.name}</h2><p><Clock size={13}/>{s.duration_minutes.toLocaleString('fa-IR')} دقیقه{s.deposit_percent?` · بیعانه ${s.deposit_percent.toLocaleString('fa-IR')}٪`:' · بدون بیعانه'}</p><strong>{toman(s.price_rial)}</strong></div><a className="client-select" href={booking+'&services='+encodeURIComponent(s.id)} aria-label={'انتخاب '+s.name}>انتخاب</a></article>)}{!services.length?<p className="client-empty">هنوز خدمتی برای رزرو منتشر نشده است.</p>:null}</section>:null}
 {tab==='info'?<section className="client-info"><h2>نشانی آرایشگاه</h2><p>{shop.document.address}</p></section>:null}
 <PublicCalendar username={shop.username??''}/>

 {sticky?<div className="client-sticky"><div><strong>{shop.document.name}</strong><small>انتخاب خدمات و زمان</small></div><Button asChild><a href={booking}>رزرو نوبت</a></Button></div>:null}</>:null}</main>
 <Dialog open={Boolean(selected)} onOpenChange={open=>{if(!open)setSelected(null)}}><DialogContent className="client-media-dialog"><DialogTitle>{selected?.kind==='story'?'استوری':'نمونه‌کار'} · {shop?.document.name}</DialogTitle><DialogDescription>{selected?.caption||'تصویر منتشرشده توسط آرایشگاه'}</DialogDescription>{selected?<><img className="client-media-image" src={`/v1/public/media/${selected.media_id}`} alt={selected.caption||'نمونه‌کار آرایشگاه'}/>{selected.kind==='story'?<div className="client-story-controls"><Button variant="outline" aria-label="استوری قبلی" disabled={stories[0]?.id===selected.id} onClick={()=>setSelected(stories[stories.findIndex(i=>i.id===selected.id)-1])}><ChevronRight/></Button><span>{(stories.findIndex(i=>i.id===selected.id)+1).toLocaleString('fa-IR')} / {stories.length.toLocaleString('fa-IR')}</span><Button variant="outline" aria-label={paused?'ادامهٔ استوری':'مکث استوری'} onClick={()=>setPaused(!paused)}>{paused?<Play/>:<Pause/>}</Button><Button variant="outline" aria-label="استوری بعدی" onClick={()=>setSelected(stories[stories.findIndex(i=>i.id===selected.id)+1]??null)}><ChevronLeft/></Button></div>:null}</>:null}</DialogContent></Dialog></div>;
}
