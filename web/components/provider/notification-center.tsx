"use client";
import { LoadingPanel } from "@/components/ui/loading";
import { Skeleton } from '@/components/ui/skeleton';
import { useCallback, useEffect, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { useRouter } from 'next/navigation';
import { Bell, CalendarDays, CheckCheck, ChevronLeft, Info, Smartphone } from 'lucide-react';
import { Dialog, DialogContent, DialogTitle, DialogDescription, DialogTrigger } from '@/components/ui/dialog';
import { RequestError } from '@/lib/api/client';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import type { ProviderContext } from './shell';
import type { ProviderNotifications as Inbox } from '@/lib/api/contract';
import './notifications.css';

const notificationTime = new Intl.DateTimeFormat('fa-IR',{month:'short',day:'numeric',hour:'2-digit',minute:'2-digit',timeZone:'Asia/Tehran'});
const PushSettingsModule = dynamic(() => import('@/components/provider/push-settings').then(module => module.PushSettings), { ssr: false, loading: () => <LoadingPanel label="در حال آماده‌سازی تنظیمات دستگاه…" size="sm" minHeight={80}/> });

// T2.4: the push/Firebase config module must not ship with the dashboard; it
// loads only after the user asks for this device.
function PushSettings({api}:{api:ProviderContext['api']}){
 const [activated,setActivated]=useState(false);
 return activated?<PushSettingsModule api={api}/>:<section className="push-settings" aria-labelledby="push-settings-title"><div className="push-settings-heading"><Smartphone size={18}/><h3 id="push-settings-title">اعلان این دستگاه</h3></div><p>برای بررسی و ثبت این دستگاه، تنظیمات اعلان را باز کن.</p><div className="push-settings-actions"><button type="button" onClick={()=>setActivated(true)}>افزودن دستگاه</button></div></section>;
}

// A notification never grants navigation to an arbitrary URL or another realm.
export function notificationHref(value:string){
 try{if(!value.startsWith('/')||value.startsWith('//')||value.includes('\\'))return '/';const url=new URL(value,window.location.origin);return url.origin===window.location.origin&&(url.pathname==='/'||/^\/provider\/(calendar|profile|services|hours|clients|setup)\/$/.test(url.pathname))?url.pathname+url.search:'/'}catch{return '/'}
}
export function NotificationCenter({api,revision,enabled=true}:{api:ProviderContext['api'];revision:number;enabled?:boolean}){
 const router=useRouter();
 const [open,setOpen]=useState(false),[unread,setUnread]=useState(false),[data,setData]=useState<Inbox|null>(null),[error,setError]=useState<Error|null>(null),[busy,setBusy]=useState(false),[loading,setLoading]=useState(true);
 const epoch=useRef(0),mounted=useRef(true);
 const load=useCallback(async(before='')=>{const generation=++epoch.current;setLoading(true);setError(null);try{const query=new URLSearchParams();if(unread)query.set('unread','1');if(before)query.set('before',before);const result=await api.call<Inbox>('/v1/provider/notifications?'+query,{fresh:true});if(mounted.current&&generation===epoch.current)setData(previous=>({...result,items:before?[...(previous?.items??[]),...result.items.filter(item=>!previous?.items.some(old=>old.id===item.id))]:result.items}));}catch(e){if(mounted.current&&generation===epoch.current&&e instanceof Error&&e.name!=='AbortError'){setError(e);if(e instanceof RequestError&&(e.status===401||e.status===403)){setData(null);setOpen(false);if(e.status===401)window.dispatchEvent(new Event('barbers-provider-revalidate'))}}}finally{if(mounted.current&&generation===epoch.current)setLoading(false)}},[api,unread]);
 useEffect(()=>{mounted.current=true;return()=>{mounted.current=false;epoch.current++}},[]);
 useEffect(()=>{if(enabled||open)void load()},[load,revision,enabled,open]);
 async function mark(ids:string[],all=false,href?:string){if(busy)return;setBusy(true);setError(null);try{await api.call('/v1/provider/notifications/read',{method:'POST',body:{ids,all}});if(!mounted.current)return;if(href){setOpen(false);router.push(notificationHref(href));return}await load()}catch(e){if(mounted.current&&e instanceof Error){setError(e);if(e instanceof RequestError&&(e.status===401||e.status===403)){setData(null);setOpen(false);if(e.status===401)window.dispatchEvent(new Event('barbers-provider-revalidate'))}else if(href){setOpen(false);router.push(notificationHref(href))}}}finally{if(mounted.current)setBusy(false)}}
 return <Dialog open={open} onOpenChange={setOpen}><DialogTrigger asChild><button className="dh-notification-button" aria-label={`اعلان‌ها${data?.unread_count?`، ${data.unread_count.toLocaleString('fa-IR')} خوانده‌نشده`:''}`}><Bell size={21}/>{data&&data.unread_count>0?<span>{data.unread_count>99?'۹۹+':data.unread_count.toLocaleString('fa-IR')}</span>:null}{error?<i aria-label="ارتباط اعلان‌ها قطع است"/>:null}</button></DialogTrigger><DialogContent className="dh-inbox"><header><DialogTitle>اعلان‌ها</DialogTitle><DialogDescription>رزروها و تغییرات دفترت، یک‌جا.</DialogDescription></header><div className="dh-inbox-toolbar"><div className="dh-switch" aria-label="نمایش اعلان‌ها"><button aria-pressed={!unread} disabled={busy} onClick={()=>{if(unread){setData(null);setUnread(false)}}}>همه</button><button aria-pressed={unread} disabled={busy} onClick={()=>{if(!unread){setData(null);setUnread(true)}}}>خوانده‌نشده</button></div><button className="dh-text-button" disabled={busy||!data?.unread_count} onClick={()=>void mark([],true)}><CheckCheck size={17}/><span>خواندن همه</span></button></div><RequestState error={error} retry={()=>{api.invalidate();void load()}}/>{loading&&!data?<Skeleton label="در حال دریافت اعلان‌ها…"/>:null}{data&&!data.items.length?<div className="dh-inbox-empty"><Bell size={28}/><h3>{unread?'همه را دیده‌ای':'هنوز اعلانی نداری'}</h3><p>{unread?'اعلان‌های تازه اینجا نمایش داده می‌شوند.':'با ثبت یا تغییر نوبت‌ها، اینجا باخبر می‌شوی.'}</p></div>:null}<ul className="dh-notice-list">{data?.items.map(item=><li key={item.id} className={item.read_at?'is-read':'is-unread'}><button disabled={busy} className="dh-notice" onClick={()=>void mark([item.id],false,item.href||'/')}><span className="dh-notice-icon">{item.kind.includes('booking')||item.kind.includes('appointment')?<CalendarDays size={19}/>:<Info size={19}/>}</span><span className="dh-notice-copy"><strong>{item.title}</strong><span>{item.body}</span><time dateTime={item.created_at}>{notificationTime.format(new Date(item.created_at))}</time></span><ChevronLeft size={16}/>{!item.read_at?<span className="sr-only">خوانده‌نشده</span>:null}</button></li>)}</ul>{data?.next_cursor?<Button className="dh-load-more" variant="outline" disabled={loading||busy} onClick={()=>void load(data.next_cursor)}>{loading?'در حال دریافت…':'اعلان‌های بیشتر'}</Button>:null}<div className="dh-push"><PushSettings api={api}/></div></DialogContent></Dialog>
}
