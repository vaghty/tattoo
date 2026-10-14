"use client";
import { useLeaveGuard } from './use-leave-guard';
import { LoadingLayer } from '@/components/ui/loading';
import { Skeleton } from '@/components/ui/skeleton';
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Plus, Users } from 'lucide-react';
import { ProviderGate, type ProviderContext } from './shell';
import type { ShopClient, ShopClients } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { useCommand } from './use-command';
export function ClientsScreen(){return <ProviderGate title="مشتری‌های تو" active="/provider/clients/">{ctx=><Clients ctx={ctx}/>}</ProviderGate>}
function Clients({ctx}:{ctx:ProviderContext}){
 const [list,setList]=useState<ShopClients>({items:[],next_cursor:''}),[loading,setLoading]=useState(true),[error,setError]=useState<Error|null>(null),[editing,setEditing]=useState<ShopClient|null>(null),[search,setSearch]=useState(''),[saved,setSaved]=useState(false),[showArchived,setShowArchived]=useState(false),[archiveConfirm,setArchiveConfirm]=useState(false);const cmd=useCommand(ctx.api);
 const read = useRef<AbortController | null>(null);
 const dirty = Boolean(editing && (editing.id ? JSON.stringify(editing) !== JSON.stringify(list.items.find(c => c.id === editing.id)) : editing.name || editing.phone));
 useLeaveGuard(dirty);
 async function load(cursor='',fresh=false){
  if(!ctx.workspace.id){setLoading(false);return}
  read.current?.abort();const controller=new AbortController();read.current=controller;
  setLoading(true);setError(null);
  try{const next=await ctx.api.call<ShopClients>('/v1/provider/clients?cursor='+encodeURIComponent(cursor),{fresh,signal:controller.signal});
   if(!controller.signal.aborted)setList(old=>({items:cursor?[...old.items,...next.items.filter(c=>!old.items.some(existing=>existing.id===c.id))]:next.items,next_cursor:next.next_cursor}));
  }catch(e){if(!controller.signal.aborted&&e instanceof Error&&e.name!=='AbortError')setError(e)}
  finally{if(read.current===controller)setLoading(false)}
 }
 useEffect(()=>{void load();return()=>read.current?.abort()},[ctx.workspace.id]); // eslint-disable-line react-hooks/exhaustive-deps
 const query=search.trim().replace(/[۰-۹]/g,c=>String('۰۱۲۳۴۵۶۷۸۹'.indexOf(c))).replace(/[٠-٩]/g,c=>String('٠١٢٣٤٥٦٧٨٩'.indexOf(c)));
 const visible=list.items.filter(c=>(showArchived||!c.archived)&&(c.name.includes(query)||c.phone.includes(query.replace(/^0(?=9)/,'+98'))));
 if(!ctx.workspace.id)return <div className="empty-workspace"><Users/><h2>اول مشخصات آرایشگاه را ذخیره کن</h2><Button asChild><Link href="/provider/setup/">تکمیل آرایشگاه</Link></Button></div>;
 return <><div className="section-toolbar"><p>شماره و نام مشتری، کنار دفتر نوبتت. این فهرست فقط برای خودت است.</p><Button onClick={()=>{cmd.clear();setEditing({id:'',name:'',phone:'',version:1,archived:false});setSaved(false);setArchiveConfirm(false)}}><Plus size={18}/>افزودن مشتری</Button></div><div className="action-row"><Button variant="outline" disabled={loading} onClick={()=>void load('',true)}>تازه‌سازی فهرست</Button><label className="toggle-label"><input type="checkbox" checked={showArchived} onChange={e=>setShowArchived(e.target.checked)}/>نمایش بایگانی</label></div><RequestState error={error} retry={()=>void load('',true)}/>{saved?<p role="status" className="saved-banner">مشتری ذخیره شد.</p>:null}<label className="client-search">جست‌وجو در مشتری‌های بارگذاری‌شده<input type="search" value={search} onChange={e=>setSearch(e.target.value)} placeholder="نام یا شماره"/></label>
  <LoadingLayer pending={loading&&list.items.length>0}><div className="client-list">{visible.map(c=><article key={c.id}><span className="person-initial">{c.name.slice(0,1)}</span><div><h2>{c.name}{c.archived?<span className="quiet-badge">بایگانی</span>:null}</h2><a dir="ltr" href={`tel:${c.phone}`}>{c.phone}</a></div><div className="client-row-actions">{!c.archived?<Button asChild><Link href={'/provider/calendar/?book=1&client='+encodeURIComponent(c.id)}>نوبت</Link></Button>:null}<Button variant="outline" onClick={()=>{cmd.clear();setEditing(c);setSaved(false);setArchiveConfirm(false)}}>ویرایش<span className="sr-only"> {c.name}</span></Button></div></article>)}</div></LoadingLayer>
  {!loading&&!error&&!list.items.length?<div className="empty-workspace"><Users size={34}/><h2>اولین مشتری را ثبت کن</h2><p>بعد از ثبت، می‌توانی برایش در تقویم نوبت بگذاری.</p></div>:null}{!loading&&!error&&list.items.length>0&&!visible.length?<p role="status" className="empty-workspace">مشتری‌ای با این فیلتر پیدا نشد. جست‌وجو یا نمایش بایگانی را تغییر بده.</p>:null}{loading&&!list.items.length?<Skeleton label="در حال خواندن مشتری‌ها…"/>:null}{list.next_cursor?<Button variant="outline" disabled={loading} onClick={()=>void load(list.next_cursor)}>مشتری‌های بیشتر</Button>:null}
  <Dialog open={Boolean(editing)} onOpenChange={open=>{if(!open&&!cmd.busy&&!cmd.unknown&&(!dirty||window.confirm('تغییرات مشتری ذخیره نشده است. پنجره بسته شود؟')))setEditing(null)}}><DialogContent className="workspace-dialog" onEscapeKeyDown={e=>{if(cmd.busy||cmd.unknown)e.preventDefault()}} onPointerDownOutside={e=>{if(cmd.busy||cmd.unknown)e.preventDefault()}}><DialogTitle className="dialog-title">{editing?.id?'ویرایش مشتری':'مشتری تازه'}</DialogTitle><DialogDescription>این شماره برای تماس خودت است؛ ثبت مشتری پیامک یا حساب کاربری ایجاد نمی‌کند.</DialogDescription><RequestState error={cmd.error}/>{editing?<form onSubmit={async e=>{e.preventDefault();if(await cmd.run('/v1/provider/clients',{method:'POST',body:editing,version:editing.id?editing.version:undefined})){setEditing(null);setSaved(true);void load()}}}><fieldset disabled={cmd.busy||cmd.unknown}><label>نام مشتری<input required maxLength={100} autoComplete="off" value={editing.name} onChange={e=>setEditing({...editing,name:e.target.value})}/></label><label>شمارهٔ مشتری<input type="tel" required maxLength={32} dir="ltr" autoComplete="off" value={editing.phone} onChange={e=>setEditing({...editing,phone:e.target.value})}/></label>{list.items.some(c=>c.id===editing.id&&c.archived)?<label className="toggle-label"><input type="checkbox" checked={!editing.archived} onChange={e=>setEditing({...editing,archived:!e.target.checked})}/>بازگرداندن از بایگانی</label>:null}</fieldset><Button type="submit" loading={cmd.busy} disabled={cmd.busy}>{cmd.busy?'در حال ذخیره…':cmd.unknown?'بررسی نتیجهٔ همان درخواست':'ذخیرهٔ مشتری'}</Button>{editing.id&&!editing.archived&&!cmd.unknown?<Button type="button" variant="outline" disabled={cmd.busy} onClick={()=>setArchiveConfirm(true)}>بایگانی مشتری</Button>:null}{archiveConfirm&&!cmd.unknown?<div className="delete-confirm"><p>مشتری از انتخاب نوبت تازه کنار می‌رود؛ نوبت‌های قبلی حفظ می‌شوند.</p><Button type="button" disabled={cmd.busy} onClick={async()=>{if(await cmd.run(`/v1/provider/clients/${editing.id}`,{method:'DELETE',version:editing.version})){setEditing(null);setSaved(true);void load()}}}>تأیید بایگانی مشتری</Button></div>:null}{cmd.error&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>{setEditing(null);void load()}}>خواندن نسخهٔ تازه</Button>:null}{cmd.error instanceof Error&&!cmd.unknown?<p className="field-note">در صورت تغییر اطلاعات در صفحهٔ دیگر، پنجره را ببند و فهرست را تازه کن.</p>:null}</form>:null}</DialogContent></Dialog>
 </>;
}
