"use client";
import { Skeleton } from '@/components/ui/skeleton';
import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Play, Camera, Scissors, Wallet, MessageSquare, Plus, CircleUserRound, Settings, Clock3, Grid3X3, ImagePlus, Share2, ChartNoAxesCombined, Gift, Users } from 'lucide-react';
import { ProviderGate, type ProviderContext } from './shell';
import type { MediaFeed, MediaItem } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import dynamic from 'next/dynamic';
import { LoadingPanel } from '@/components/ui/loading';
import type { ProfileEdit } from './profile-editor';
import { publicProfileURL } from '@/lib/public-site';
const ShareKit = dynamic(() => import('./share-kit').then(m=>m.ShareKit), {ssr:false,loading:()=> <LoadingPanel label="در حال آماده‌کردن ابزار معرفی صفحه…"/>});
const ProfileEditor = dynamic(() => import('./profile-editor').then(m => m.ProfileEditor), { ssr: false, loading: () => <LoadingPanel label="در حال باز کردن ویرایشگر…"/> });
export function ProfileScreen(){return <ProviderGate title="صفحهٔ من" active="/provider/profile/">{ctx=><Profile ctx={ctx}/>}</ProviderGate>}
function Profile({ctx}:{ctx:ProviderContext}){
 const [sharing,setSharing]=useState(false);
 const [feed,setFeed]=useState<MediaFeed|null>(null),[error,setError]=useState<Error|null>(null),[loading,setLoading]=useState(true),[tab,setTab]=useState<'post'|'story'>('post'),[editor,setEditor]=useState<ProfileEdit|null>(null),[notice,setNotice]=useState('');
 async function load(fresh=false){if(!ctx.workspace.id){setLoading(false);return}setLoading(true);setError(null);try{setFeed(await ctx.api.call<MediaFeed>('/v1/provider/content',{fresh}))}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{setLoading(false)}}
 useEffect(()=>{void load()},[]); // eslint-disable-line react-hooks/exhaustive-deps
 function start(kind:'post'|'story'|'avatar',item?:MediaItem){setEditor({kind,item:item??null});setError(null);setNotice('')}
 const avatar=feed?.avatar_media_id;
 if(!ctx.workspace.id)return <div className="empty-workspace"><CircleUserRound size={36}/><h2>اول آرایشگاهت را معرفی کن</h2><p>بعد عکس پروفایل، نمونه‌کار و استوری‌ها را اضافه کن.</p><Button asChild><Link href="/provider/setup/">تکمیل پروفایل</Link></Button></div>;
 return <>
  <section className="social-profile"><div className="social-profile-top"><button className="social-avatar" onClick={()=>start('avatar')} aria-label="تغییر عکس پروفایل" disabled={!feed}>{avatar?<img src={`/v1/provider/media/${avatar}`} alt="عکس پروفایل آرایشگاه"/>:<span>{ctx.workspace.document.name.slice(0,1)||'و'}</span>}<Camera size={20}/></button><div className="social-identity"><h2>{ctx.workspace.document.name}</h2><p>{ctx.workspace.document.owner_name}</p><span className="profile-publish-status" data-published={ctx.workspace.published}>{ctx.workspace.published ? 'صفحه منتشر شده' : 'پیش‌نویس صفحه'}</span></div></div><div className="social-bio"><b>{ctx.workspace.document.neighborhood}</b><p>{ctx.workspace.document.address}</p></div><div className="profile-actions-real"><Button asChild variant="outline"><Link href="/provider/setup/">ویرایش صفحه</Link></Button><Button asChild variant="outline"><Link href="/provider/account/"><Settings size={17}/>حساب و تنظیمات</Link></Button>{ctx.workspace.published?<Button asChild variant="outline"><a href={publicProfileURL(ctx.workspace.username, ctx.workspace.public_url)}><Share2 size={17}/>صفحهٔ عمومی</a></Button>:null}</div>
  <nav className="profile-management" aria-label="مدیریت صفحه"><Link href="/provider/services/"><Scissors/>خدمات و قیمت‌ها</Link><Link href="/provider/hours/"><Clock3/>ساعت کاری</Link><Link href="/provider/clients/"><Users/>مشتری‌ها</Link><Link href="/provider/reports/"><ChartNoAxesCombined/>گزارش کسب‌وکار</Link><Link href="/provider/money/"><Wallet/>کیف پول و برداشت</Link><Link href="/provider/offers/"><Gift/>پیشنهادها و تخفیف‌ها</Link><Link href="/provider/campaigns/"><MessageSquare/>پیامک به مشتریان</Link></nav></section>

  {ctx.workspace.published?<><Button variant="outline" onClick={()=>setSharing(v=>!v)} aria-expanded={sharing}><Share2 size={17}/>لینک رزرو و ابزار معرفی صفحه</Button>{sharing?<ShareKit username={ctx.workspace.username} name={ctx.workspace.document.name} publicURL={ctx.workspace.public_url}/>:null}</>:null}
  <RequestState error={error} retry={()=>void load(true)}/>{notice?<p role="status" className="autosave-toast">{notice}</p>:null}
  <div className="portfolio-toolbar"><div className="portfolio-tabs" role="group" aria-label="نوع محتوا"><button aria-pressed={tab==='post'} onClick={()=>setTab('post')}><Grid3X3 size={18}/>نمونه‌کارها</button><button aria-pressed={tab==='story'} onClick={()=>setTab('story')}><CircleUserRound size={18}/>استوری‌ها</button></div><Button variant="outline" disabled={!feed} onClick={()=>start(tab)}><Plus size={18}/>{tab==='post'?'نمونه‌کار تازه':'استوری تازه'}</Button></div>
  {loading&&!feed?<Skeleton label="در حال خواندن محتوا…" variant="grid"/>:null}
  <div className="portfolio-grid">{feed?.items.filter(i=>i.kind===tab).map(i=><button key={i.id} className="portfolio-item" onClick={()=>start(i.kind,i)} aria-label={`ویرایش ${i.kind==='post'?'نمونه‌کار':'استوری'} ${i.caption||'بدون توضیح'}`}>{i.mime==='video/mp4'?<div className="portfolio-video"><Play size={24}/><span className="sr-only">ویدیو</span></div>:<img src={`/v1/provider/media/${i.media_id}`} alt={i.caption||'تصویر آرایشگاه'} loading="lazy" decoding="async"/>}{i.archived?<span>بایگانی</span>:i.expires_at&&Date.parse(i.expires_at)<Date.now()?<span>پایان‌یافته</span>:null}</button>)}</div>
  {!loading&&!error&&feed&&!feed.items.some(i=>i.kind===tab)?<div className="empty-workspace"><ImagePlus size={36}/><h2>{tab==='post'?'نمونه‌کارت را نشان بده':'یک لحظه از روزت'}</h2><p>{tab==='post'?'یک عکس روشن و توضیح کوتاه برای معرفی کارت کافی است.':'استوری پس از ۲۴ ساعت از صفحهٔ عمومی کنار می‌رود.'}</p></div>:null}
  {editor&&feed?<ProfileEditor key={editor.kind+':'+(editor.item?.id??'new')} api={ctx.api} feed={feed} edit={editor} onClose={refresh=>{setEditor(null);if(refresh)void load(true)}} onSaved={()=>{setEditor(null);setNotice('تغییرات ذخیره شد.');void load()}}/>:null}
 </>;
}
