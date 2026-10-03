"use client";
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { ChevronDown, CalendarDays, Scissors, Clock3, Users, UserRound } from 'lucide-react';
import { useSession } from './session-provider';
import { LoadingOrb } from '@/components/ui/loading-orb';
import type { AuthProfile, MediaFeed } from '@/lib/api/contract';

export function ProfileMenu({knownProfile,profileLoading}:{knownProfile?:AuthProfile|null;profileLoading?:boolean}={}){
 const providerSession=useSession('provider'),customerSession=useSession('customer');
 const profile=knownProfile===undefined?(providerSession.status==='authenticated'?providerSession.profile:providerSession.status==='anonymous'&&customerSession.status==='authenticated'?customerSession.profile:null):knownProfile;
 const loading=profileLoading??(providerSession.status==='unknown'||(providerSession.status==='anonymous'&&customerSession.status==='unknown'));
 const [open,setOpen]=useState(false),[avatar,setAvatar]=useState('');
 const root=useRef<HTMLDivElement>(null);
 useEffect(()=>{if(knownProfile===undefined)void providerSession.session.ensure()},[knownProfile,providerSession.session]);
 useEffect(()=>{if(knownProfile===undefined&&providerSession.status==='anonymous')void customerSession.session.ensure()},[knownProfile,providerSession.status,customerSession.session]);
 useEffect(()=>{
  let alive=true;setOpen(false);setAvatar('');
  if(profile?.realm==='provider'&&profile.memberships.length&&!providerSession.suspended){
   // Avatar is secondary: it never blocks the menu or the page.
   void providerSession.session.api.call<MediaFeed>('/v1/provider/content').then(feed=>{if(alive)setAvatar(feed.avatar_media_id)}).catch(()=>{});
  }
  return()=>{alive=false};
 },[profile?.id,providerSession.suspended,providerSession.session]);
 useEffect(()=>{const outside=(e:PointerEvent)=>{if(!root.current?.contains(e.target as Node))setOpen(false)};document.addEventListener('pointerdown',outside);return()=>document.removeEventListener('pointerdown',outside)},[]);
 if(loading||providerSession.suspended||customerSession.suspended)return <LoadingOrb label="در حال بررسی…" compact/>;
 if(!profile)return <Link className="header-login" href="/login/">ورود آرایشگر</Link>;
 const provider=profile.realm==='provider';
 const links=provider?[["/","خانه",CalendarDays],["/provider/calendar/","تقویم و وقت خالی",Clock3],["/provider/clients/","مشتری‌ها",Users],["/provider/services/","خدمات",Scissors],["/provider/profile/","پروفایل آرایشگاه",UserRound],["/provider/account/","حساب و مشخصات",UserRound],["/landing/","دربارهٔ وقتی",Scissors]]as const:[["/account/","حساب من",UserRound]]as const;
 return <div className="profile-menu" ref={root} onPointerEnter={e=>{if(e.pointerType==='mouse')setOpen(true)}} onPointerLeave={e=>{if(e.pointerType==='mouse'&&!root.current?.contains(document.activeElement))setOpen(false)}} onBlur={e=>{if(!e.currentTarget.contains(e.relatedTarget))setOpen(false)}} onKeyDown={e=>{if(e.key==='Escape'){setOpen(false);root.current?.querySelector('button')?.focus()}}}>
  <button className="profile-trigger" aria-expanded={open} aria-controls="profile-links" onClick={()=>setOpen(v=>!v)}><span className="person-initial">{avatar?<img src={`/v1/provider/media/${avatar}`} alt=""/>:(profile.name||'و').slice(0,1)}</span><span>{profile.name||'حساب من'}<small>{provider?'آرایشگر':'مشتری'}</small></span><ChevronDown size={16}/></button>
  {open?<div id="profile-links" className="profile-popover"><p>{profile.name||'حساب من'}<bdi dir="ltr">{profile.phone}</bdi></p><nav aria-label="حساب کاربری">{links.map(([href,label,Icon])=><Link key={href} href={href} onClick={()=>setOpen(false)}><Icon size={18}/>{label}</Link>)}</nav></div>:null}
 </div>;
}
