"use client";
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { ChevronDown, CalendarDays, Scissors, Clock3, Users, UserRound } from 'lucide-react';
import { authClient } from '@/lib/api/auth';
import type { AuthProfile, MediaFeed } from '@/lib/api/contract';

export function ProfileMenu({knownProfile,profileLoading}:{knownProfile?:AuthProfile|null;profileLoading?:boolean}={}){
 const [loadedProfile,setProfile]=useState<AuthProfile|null>(null);const [localLoading,setLoading]=useState(true);
 const profile=knownProfile===undefined?loadedProfile:knownProfile;const loading=profileLoading??localLoading;const [open,setOpen]=useState(false);const [avatar,setAvatar]=useState('');
 const root=useRef<HTMLDivElement>(null);
 useEffect(()=>{
  const p=authClient('provider'),c=authClient('customer');let generation=0;let alive=true;
  const load=async()=>{const g=++generation;setProfile(null);setAvatar('');setOpen(false);setLoading(true);try{let found:AuthProfile|null=null;
   if(knownProfile!==undefined){found=knownProfile}else{try{found=await p.profile()}catch{try{found=await c.profile()}catch{}}}
   let photo='';if(found?.realm==='provider'&&found.memberships.length){try{photo=(await p.call<MediaFeed>('/v1/provider/content')).avatar_media_id}catch{}}
   if(alive&&g===generation){setProfile(found);setAvatar(photo)}
  }finally{if(alive&&g===generation)setLoading(false)}};
  const invalidate=()=>{p.dispose();c.dispose();void load()};
  const visibility=()=>{if(document.hidden){generation++;p.dispose();c.dispose();setProfile(null);setOpen(false);setLoading(true)}else void load()};
  const channel='BroadcastChannel'in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=invalidate;
  document.addEventListener('visibilitychange',visibility);window.addEventListener('barbers-session',invalidate);void load();
  return()=>{alive=false;generation++;p.dispose();c.dispose();channel?.close();document.removeEventListener('visibilitychange',visibility);window.removeEventListener('barbers-session',invalidate)};
 },[knownProfile?.id,knownProfile===undefined]);
 useEffect(()=>{const outside=(e:PointerEvent)=>{if(!root.current?.contains(e.target as Node))setOpen(false)};document.addEventListener('pointerdown',outside);return()=>document.removeEventListener('pointerdown',outside)},[]);
 if(loading)return <span className="profile-loading" role="status">در حال بررسی…</span>;
 if(!profile)return <Link className="header-login" href="/login/">ورود آرایشگر</Link>;
 const provider=profile.realm==='provider';
 const links=provider?[["/","خانه",CalendarDays],["/provider/calendar/","تقویم و وقت خالی",Clock3],["/provider/clients/","مشتری‌ها",Users],["/provider/services/","خدمات",Scissors],["/provider/profile/","پروفایل آرایشگاه",UserRound],["/provider/account/","حساب و مشخصات",UserRound],["/landing/","دربارهٔ وقتی",Scissors]]as const:[["/account/","حساب من",UserRound]]as const;
 return <div className="profile-menu" ref={root} onPointerEnter={e=>{if(e.pointerType==='mouse')setOpen(true)}} onPointerLeave={e=>{if(e.pointerType==='mouse'&&!root.current?.contains(document.activeElement))setOpen(false)}} onBlur={e=>{if(!e.currentTarget.contains(e.relatedTarget))setOpen(false)}} onKeyDown={e=>{if(e.key==='Escape'){setOpen(false);root.current?.querySelector('button')?.focus()}}}>
  <button className="profile-trigger" aria-expanded={open} aria-controls="profile-links" onClick={()=>setOpen(v=>!v)}><span className="person-initial">{avatar?<img src={`/v1/provider/media/${avatar}`} alt=""/>:(profile.name||'و').slice(0,1)}</span><span>{profile.name||'حساب من'}<small>{provider?'آرایشگر':'مشتری'}</small></span><ChevronDown size={16}/></button>
  {open?<div id="profile-links" className="profile-popover"><p>{profile.name||'حساب من'}<bdi dir="ltr">{profile.phone}</bdi></p><nav aria-label="حساب کاربری">{links.map(([href,label,Icon])=><Link key={href} href={href} onClick={()=>setOpen(false)}><Icon size={18}/>{label}</Link>)}</nav></div>:null}
 </div>;
}
