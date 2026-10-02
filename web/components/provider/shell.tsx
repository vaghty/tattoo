"use client";
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { CalendarDays, Clock3, Scissors, Users, UserRound, Store } from 'lucide-react';
import { authClient } from '@/lib/api/auth';
import { RequestError } from '@/lib/api/client';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { RequestState } from '@/components/ui/request-state';
import { ProfileMenu } from '@/components/auth/profile-menu';

export type ProviderContext={profile:AuthProfile;workspace:Workspace;setWorkspace:(w:Workspace)=>void;api:ReturnType<typeof authClient>};
const links=[['/provider/','روز من',CalendarDays],['/provider/calendar/','تقویم',Clock3],['/provider/services/','خدمات',Scissors],['/provider/hours/','زمان آزاد',Clock3],['/provider/profile/','پروفایل',UserRound]]as const;
export function ProviderGate({title,active,children}:{title:string;active:string;children:(ctx:ProviderContext)=>React.ReactNode}){
 const api=useRef(authClient('provider'));const [profile,setProfile]=useState<AuthProfile|null>(null);const [workspace,setWorkspace]=useState<Workspace|null>(null);const [error,setError]=useState<Error|null>(null);const [loading,setLoading]=useState(true);
 async function load(){setLoading(true);setError(null);try{const [p,w]=await Promise.all([api.current.profile(),api.current.call<Workspace>('/v1/provider/workspace')]);setProfile(previous=>{if(previous&&previous.id!==p.id){setWorkspace(null);window.location.reload()}return p});setWorkspace(previous=>previous??w)}catch(e){if(e instanceof RequestError&&e.status===401){window.location.replace('/login/?realm=provider&next='+encodeURIComponent(window.location.pathname));return}if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{setLoading(document.hidden)}}
 useEffect(()=>{const a=api.current;void load();const invalidate=()=>{a.dispose();setProfile(null);setWorkspace(null);window.location.replace('/login/?realm=provider&next='+encodeURIComponent(window.location.pathname))};const channel='BroadcastChannel'in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=(e)=>{if(e.data.realm==='provider')invalidate()};
 const visibility=()=>{if(document.hidden){setLoading(true)}else void load()};document.addEventListener('visibilitychange',visibility);
 return()=>{a.dispose();channel?.close();document.removeEventListener('visibilitychange',visibility)};
 // The client lifetime matches the protected screen.
 // eslint-disable-next-line react-hooks/exhaustive-deps
 },[]);
 return <div className="provider-shell"><header className="provider-header"><Link href="/" className="brand"><img src="/logo.svg" width={44} height={44} alt=""/><span>وقتی</span></Link><ProfileMenu/></header><div className="provider-layout"><aside className="provider-sidebar"><p>دفتر آرایشگاه</p><nav aria-label="مدیریت آرایشگاه">{links.map(([href,label,Icon])=><Link key={href} href={href} aria-current={active===href?'page':undefined}><Icon size={19}/><span>{label}</span></Link>)}</nav></aside><main id="main" className="provider-main"><div className="page-heading"><h1>{title}</h1><span>به وقت تهران</span></div>{loading?<p role="status" className="workspace-loading">در حال باز کردن دفترت…</p>:null}<RequestState error={error} retry={()=>void load()}/>{profile&&workspace?<div hidden={loading}>{children({profile,workspace,setWorkspace,api:api.current})}</div>:null}</main></div></div>;
}
export const weekdays=[{day:6,name:'شنبه'},{day:0,name:'یکشنبه'},{day:1,name:'دوشنبه'},{day:2,name:'سه‌شنبه'},{day:3,name:'چهارشنبه'},{day:4,name:'پنجشنبه'},{day:5,name:'جمعه'}];
export const money=(rial:string)=>/^[0-9]+$/.test(rial)?BigInt(rial).toLocaleString('fa-IR')+' ریال':'قیمت نامعتبر';
export function today(){const parts=new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Tehran',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(new Date());return ['year','month','day'].map(k=>parts.find(p=>p.type===k)?.value).join('-')}
export const dateLabel=(date:string)=>new Intl.DateTimeFormat('fa-IR',{dateStyle:'full',timeZone:'Asia/Tehran'}).format(new Date(date+'T12:00:00+03:30'));
export const timeLabel=(date:string)=>new Intl.DateTimeFormat('fa-IR',{timeStyle:'short',timeZone:'Asia/Tehran'}).format(new Date(date));
