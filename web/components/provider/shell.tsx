"use client";
import { Skeleton } from '@/components/ui/skeleton';
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Clock3, Scissors, UserRound, House } from 'lucide-react';
import { authClient } from '@/lib/api/auth';
import { RequestError } from '@/lib/api/client';
import type { AuthProfile, Workspace } from '@/lib/api/contract';
import { RequestState } from '@/components/ui/request-state';
import { ProfileMenu } from '@/components/auth/profile-menu';

export type ProviderContext={profile:AuthProfile;workspace:Workspace;setWorkspace:(w:Workspace)=>void;api:ReturnType<typeof authClient>};
const links=[['/','خانه',House],['/provider/calendar/','تقویم',Clock3],['/provider/services/','خدمات',Scissors],['/provider/hours/','زمان آزاد',Clock3],['/provider/profile/','پروفایل',UserRound]]as const;
export function ProviderGate({title,active,children,guest}:{title:string;active:string;guest?:React.ReactNode;children:(ctx:ProviderContext)=>React.ReactNode}){
 const [signedOut,setSignedOut]=useState(false);const inFlight=useRef(false);const mounted=useRef(true);
 const api=useRef(authClient('provider'));const [profile,setProfile]=useState<AuthProfile|null>(null);const [workspace,setWorkspace]=useState<Workspace|null>(null);const [error,setError]=useState<Error|null>(null);const [loading,setLoading]=useState(true);
 async function load(){if(inFlight.current)return;inFlight.current=true;setLoading(true);setError(null);try{const [p,w]=await Promise.all([api.current.profile(),api.current.call<Workspace>('/v1/provider/workspace')]);if(!mounted.current)return;setProfile(previous=>{if(previous&&previous.id!==p.id){setWorkspace(null);window.location.reload()}return p});setSignedOut(false);setWorkspace(previous=>previous??w)}catch(e){if(!mounted.current)return;if(e instanceof RequestError&&e.status===401){if(guest){setProfile(null);setWorkspace(null);setSignedOut(true);return}window.location.replace('/login/?realm=provider&next='+encodeURIComponent(window.location.pathname));return}if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{inFlight.current=false;if(mounted.current)setLoading(document.hidden)}}
 useEffect(()=>{mounted.current=true;const a=api.current;void load();const invalidate=()=>{a.dispose();setProfile(null);setWorkspace(null);window.location.replace('/login/?realm=provider&next='+encodeURIComponent(window.location.pathname))};const channel='BroadcastChannel'in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=(e)=>{if(e.data.realm==='provider')invalidate()};
 const visibility=()=>{if(document.hidden){setLoading(true)}else void load()};document.addEventListener('visibilitychange',visibility);const focus=()=>{if(active==='/'&&!document.hidden)void load()};window.addEventListener('focus',focus);window.addEventListener('barbers-provider-revalidate',focus);
 return()=>{mounted.current=false;a.dispose();channel?.close();document.removeEventListener('visibilitychange',visibility);window.removeEventListener('focus',focus);window.removeEventListener('barbers-provider-revalidate',focus)};
 // The client lifetime matches the protected screen.
 // eslint-disable-next-line react-hooks/exhaustive-deps
 },[]);
 if(signedOut&&guest)return <>{guest}</>;
 return <div className="provider-shell"><header className="provider-header"><Link href="/" className="brand"><img src="/logo.svg" width={44} height={44} alt=""/><span>وقتی</span></Link><ProfileMenu knownProfile={loading||error?null:profile} profileLoading={loading}/></header><div className="provider-layout"><aside className="provider-sidebar"><p>دفتر آرایشگاه</p><nav aria-label="مدیریت آرایشگاه">{links.map(([href,label,Icon])=><Link key={href} href={href} aria-current={active===href?'page':undefined}><Icon size={19}/><span>{label}</span></Link>)}</nav></aside><main id="main" className="provider-main"><div className="page-heading"><h1>{title}</h1><span>به وقت تهران</span></div>{loading?<Skeleton label="در حال باز کردن دفترت…"/>:null}<RequestState error={error} retry={()=>void load()}/>{profile&&workspace&&!(active==='/'&&(loading||error))?<div hidden={loading||Boolean(error)}>{children({profile,workspace,setWorkspace,api:api.current})}</div>:null}</main></div></div>;
}
export { weekdays, money, today, dateLabel, timeLabel } from '@/lib/format';
