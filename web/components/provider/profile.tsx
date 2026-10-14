"use client";
import { Skeleton } from '@/components/ui/skeleton';
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Camera, Scissors, Wallet, MessageSquare, Plus, Grid3X3, CircleUserRound, Settings, Users, Clock3, ImagePlus, Archive, Trash2, Share2 } from 'lucide-react';
import { ProviderGate, type ProviderContext } from './shell';
import type { MediaAsset, MediaFeed, MediaItem } from '@/lib/api/contract';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError } from '@/lib/api/client';
import { useCommand } from './use-command';
import { useLeaveGuard } from './use-leave-guard';
export function ProfileScreen(){return <ProviderGate title="پروفایل آرایشگاه" active="/provider/profile/">{ctx=><Profile ctx={ctx}/>}</ProviderGate>}
function Profile({ctx}:{ctx:ProviderContext}){
 const [feed,setFeed]=useState<MediaFeed|null>(null),[error,setError]=useState<Error|null>(null),[loading,setLoading]=useState(true),[tab,setTab]=useState<'post'|'story'>('post'),[editor,setEditor]=useState<'post'|'story'|'avatar'|null>(null),[item,setItem]=useState<MediaItem|null>(null),[caption,setCaption]=useState(''),[file,setFile]=useState<File|null>(null),[asset,setAsset]=useState<MediaAsset|null>(null),[uploading,setUploading]=useState(false),[uploadUnknown,setUploadUnknown]=useState(false),[notice,setNotice]=useState(''),[deleting,setDeleting]=useState(false);
 const uploadKey=useRef(''),uploadLock=useRef(false);const cmd=useCommand(ctx.api);
 async function load(fresh=false){if(!ctx.workspace.id){setLoading(false);return}setLoading(true);setError(null);try{setFeed(await ctx.api.call<MediaFeed>('/v1/provider/content',{fresh}))}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{setLoading(false)}}
 useEffect(()=>{void load()},[]); // eslint-disable-line react-hooks/exhaustive-deps
 function start(kind:'post'|'story'|'avatar',existing?:MediaItem){cmd.clear();setEditor(kind);setItem(existing??null);setCaption(existing?.caption??'');setFile(null);setAsset(null);uploadKey.current='';setUploadUnknown(false);setError(null);setNotice('');setDeleting(false)}
 async function submit(){
  if(uploadLock.current||cmd.busy||!editor||!feed)return;uploadLock.current=true;setUploading(true);setError(null);
  try{if(cmd.unknown){if(await cmd.run('/v1/provider/content',{method:'POST'})){setEditor(null);setNotice('تغییرات ذخیره شد.');void load()}return}let mediaID=item?.media_id??asset?.id;
   if(file&&!mediaID){if(!uploadKey.current)uploadKey.current=commandKey();const form=new FormData();form.append('file',file);try{const result=await ctx.api.call<MediaAsset>('/v1/provider/media',{method:'POST',body:form,key:uploadKey.current,timeoutMs:30000});setAsset(result);mediaID=result.id;setUploadUnknown(false)}catch(e){setUploadUnknown((e instanceof Error&&e.name==='AbortError')||(e instanceof RequestError&&(e.outcomeUnknown||e.code==='command.in_flight')));throw e}}
   if(!mediaID)throw new Error('یک تصویر JPEG یا PNG انتخاب کن.');
   const success=editor==='avatar'?await cmd.run('/v1/provider/avatar',{method:'POST',body:{media_id:mediaID},version:feed.version}):item?await cmd.run(`/v1/provider/content/${item.id}`,{method:'PATCH',body:{caption,archived:item.archived},version:item.version}):await cmd.run('/v1/provider/content',{method:'POST',body:{media_id:mediaID,kind:editor,caption}});
   if(success){setEditor(null);setNotice('تغییرات ذخیره شد.');void load()}
  }catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{uploadLock.current=false;setUploading(false)}
 }
 async function action(kind:'archive'|'delete'|'clear-avatar'){
  if(!feed)return;let ok=false;
  if(kind==='clear-avatar')ok=await cmd.run('/v1/provider/avatar',{method:'POST',body:{media_id:''},version:feed.version});
  else if(item)ok=await cmd.run(`/v1/provider/content/${item.id}`,{method:kind==='delete'?'DELETE':'PATCH',version:item.version,...(kind==='archive'?{body:{caption:item.caption,archived:!item.archived}}:{})});
  if(ok){setEditor(null);setNotice('تغییرات ذخیره شد.');void load()}
 }
 const dirty=Boolean(editor&&(file||caption!==(item?.caption??'')));
 useLeaveGuard(uploading||uploadUnknown||dirty);
 const locked=uploading||cmd.busy||cmd.unknown||uploadUnknown;
 const avatar=feed?.avatar_media_id;
 if(!ctx.workspace.id)return <div className="empty-workspace"><CircleUserRound size={36}/><h2>اول آرایشگاهت را معرفی کن</h2><p>بعد عکس پروفایل، نمونه‌کار و استوری‌ها را اضافه کن.</p><Button asChild><Link href="/provider/setup/">تکمیل پروفایل</Link></Button></div>;
 return <>
  <section className="social-profile"><div className="social-profile-top"><button className="social-avatar" onClick={()=>start('avatar')} aria-label="تغییر عکس پروفایل" disabled={!feed}>{avatar?<img src={`/v1/provider/media/${avatar}`} alt="عکس پروفایل آرایشگاه"/>:<span>{ctx.workspace.document.name.slice(0,1)||'و'}</span>}<Camera size={20}/></button><div className="social-identity"><h2>{ctx.workspace.document.name}</h2><p>{ctx.workspace.document.owner_name}</p><span>{ctx.workspace.published?'صفحهٔ عمومی منتشر است':'صفحه هنوز منتشر نشده'}</span></div></div><div className="social-bio"><b>{ctx.workspace.document.neighborhood}</b><p>{ctx.workspace.document.address}</p></div><div className="profile-actions-real"><Button asChild variant="outline"><Link href="/provider/setup/">ویرایش پروفایل</Link></Button><Button asChild variant="outline"><Link href="/provider/account/"><Settings size={17}/>حساب و تنظیمات</Link></Button>{ctx.workspace.published?<Button asChild variant="outline"><a href={`/business/@${ctx.workspace.username}`}><Share2 size={17}/>صفحهٔ عمومی</a></Button>:null}</div>
  <nav className="profile-management" aria-label="مدیریت صفحه"><Link href="/provider/services/"><Scissors/>خدمات و قیمت‌ها</Link><Link href="/provider/hours/"><Clock3/>ساعت کاری</Link><Link href="/provider/money/"><Wallet/>کیف پول و برداشت</Link><Link href="/provider/campaigns/"><MessageSquare/>پیامک به مشتریان</Link></nav></section>

  <RequestState error={error} retry={()=>void load(true)}/>{notice?<p role="status" className="saved-banner">{notice}</p>:null}
  <div className="portfolio-toolbar"><div className="portfolio-tabs" role="group" aria-label="نوع محتوا"><button aria-pressed={tab==='post'} onClick={()=>setTab('post')}><Grid3X3 size={18}/>پست‌ها</button><button aria-pressed={tab==='story'} onClick={()=>setTab('story')}><CircleUserRound size={18}/>استوری‌ها</button></div><Button variant="outline" disabled={!feed} onClick={()=>start(tab)}><Plus size={18}/>{tab==='post'?'پست تازه':'استوری تازه'}</Button></div>
  {loading&&!feed?<Skeleton label="در حال خواندن محتوا…" variant="grid"/>:null}
  <div className="portfolio-grid">{feed?.items.filter(i=>i.kind===tab).map(i=><button key={i.id} className="portfolio-item" onClick={()=>start(i.kind,i)} aria-label={`ویرایش ${i.kind==='post'?'پست':'استوری'} ${i.caption||'بدون توضیح'}`}><img src={`/v1/provider/media/${i.media_id}`} alt={i.caption||'تصویر آرایشگاه'} loading="lazy" decoding="async"/>{i.archived?<span>بایگانی</span>:i.expires_at&&Date.parse(i.expires_at)<Date.now()?<span>پایان‌یافته</span>:null}</button>)}</div>
  {!loading&&!error&&feed&&!feed.items.some(i=>i.kind===tab)?<div className="empty-workspace"><ImagePlus size={36}/><h2>{tab==='post'?'نمونه‌کارت را نشان بده':'یک لحظه از روزت'}</h2><p>{tab==='post'?'یک عکس روشن و توضیح کوتاه برای معرفی کارت کافی است.':'استوری پس از ۲۴ ساعت از صفحهٔ عمومی کنار می‌رود.'}</p></div>:null}
  <Dialog open={Boolean(editor)} onOpenChange={open=>{if(!open&&!locked&&(!dirty||window.confirm('تغییرات ذخیره نشده است. پنجره بسته شود؟'))){setEditor(null);setError(null)}}}><DialogContent className="workspace-dialog"><DialogTitle className="dialog-title">{editor==='avatar'?'عکس پروفایل':item?'ویرایش محتوا':editor==='story'?'استوری تازه':'پست تازه'}</DialogTitle><DialogDescription>فقط JPEG یا PNG، تا ۵ مگابایت. عکس‌ها برای صفحهٔ خودت ذخیره می‌شوند.</DialogDescription><RequestState error={error??cmd.error}/>{editor?<form onSubmit={e=>{e.preventDefault();void submit()}}><fieldset disabled={locked}>{item||asset?<img className="media-preview" src={`/v1/provider/media/${item?.media_id??asset?.id}`} alt="تصویر انتخاب‌شده"/>:<label>انتخاب عکس<input type="file" accept="image/jpeg,image/png" onChange={e=>{const chosen=e.target.files?.[0]??null;if(chosen&&chosen.size>5*1024*1024){setError(new Error('حجم عکس باید کمتر از ۵ مگابایت باشد.'));e.target.value='';setFile(null);return}setFile(chosen);setError(null);uploadKey.current=''}}/></label>}{editor!=='avatar'?<label>توضیح<textarea maxLength={1000} rows={3} value={caption} onChange={e=>setCaption(e.target.value)} placeholder="دربارهٔ این نمونه‌کار بنویس…"/></label>:null}</fieldset><Button type="submit" disabled={uploading||cmd.busy||(!cmd.unknown&&!file&&!item&&!asset)}>{uploading||cmd.busy?'در حال ذخیره…':cmd.unknown||uploadUnknown?'بررسی نتیجهٔ همان درخواست':'ذخیره'}</Button>{item&&!locked?<div className="action-row"><Button type="button" variant="outline" onClick={()=>void action('archive')}><Archive size={16}/>{item.archived?'بازگرداندن از بایگانی':'بایگانی'}</Button><Button type="button" variant="outline" onClick={()=>setDeleting(true)}><Trash2 size={16}/>حذف</Button></div>:null}{deleting&&!locked?<div className="delete-confirm"><p>این محتوا از صفحه حذف شود؟</p><Button type="button" onClick={()=>void action('delete')}>تأیید حذف محتوا</Button></div>:null}{editor==='avatar'&&avatar&&!locked?<Button type="button" variant="outline" onClick={()=>void action('clear-avatar')}>حذف عکس پروفایل</Button>:null}{cmd.error&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>{setEditor(null);void load()}}>خواندن نسخهٔ تازه</Button>:null}</form>:null}</DialogContent></Dialog>
 </>;
}
