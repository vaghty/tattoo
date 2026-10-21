"use client";
import "@/components/ui/setup-controls.css";
import { useEffect, useRef, useState } from 'react';
import { Archive, Trash2 } from 'lucide-react';
import type { MediaAsset, MediaFeed, MediaItem } from '@/lib/api/contract';
import type { ProviderContext } from './shell';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError } from '@/lib/api/client';
import { useCommand } from './use-command';
import { useLeaveGuard } from './use-leave-guard';

export type ProfileEdit = { kind: 'post' | 'story' | 'avatar'; item: MediaItem | null };

// Keep the upload and exact-command recovery state mounted until the dialog can
// safely close. None of this editor is needed to read the provider's portfolio.
export function ProfileEditor({ api, feed, edit, onClose, onSaved }: {
 api: ProviderContext['api']; feed: MediaFeed; edit: ProfileEdit;
 onClose: (refresh?: boolean) => void; onSaved: () => void;
}) {
 const field=useRef<HTMLTextAreaElement>(null),fileField=useRef<HTMLInputElement>(null);
 const editor=edit.kind,item=edit.item;
 const [caption,setCaption]=useState(item?.caption??''),[file,setFile]=useState<File|null>(null),[asset,setAsset]=useState<MediaAsset|null>(null),[uploading,setUploading]=useState(false),[uploadUnknown,setUploadUnknown]=useState(false),[error,setError]=useState<Error|null>(null),[deleting,setDeleting]=useState(false);
 const uploadKey=useRef(''),uploadLock=useRef(false),cmd=useCommand(api);
 const dirty=Boolean(file||caption!==(item?.caption??''));
 useLeaveGuard(uploading||uploadUnknown||dirty);
 const locked=uploading||cmd.busy||cmd.unknown||uploadUnknown,avatar=feed.avatar_media_id;

 useEffect(()=>{if((error||cmd.error)&&!locked)(field.current||fileField.current)?.focus()},[error,cmd.error,locked]);
 async function submit(selected=file){
  if(uploadLock.current||cmd.busy)return;uploadLock.current=true;setUploading(true);setError(null);
  try{
   if(cmd.unknown){if(await cmd.run('/v1/provider/content',{method:'POST'}))onSaved();return}
   let mediaID=item?.media_id??asset?.id;
   if(selected&&!mediaID){
    if(!uploadKey.current)uploadKey.current=commandKey();
    const form=new FormData();form.append('file',selected);
    try{const result=await api.call<MediaAsset>('/v1/provider/media',{method:'POST',body:form,key:uploadKey.current,timeoutMs:30000});setAsset(result);mediaID=result.id;setUploadUnknown(false)}
    catch(e){setUploadUnknown((e instanceof Error&&e.name==='AbortError')||(e instanceof RequestError&&(e.outcomeUnknown||e.code==='command.in_flight')));throw e}
   }
   if(!mediaID)throw new Error('یک تصویر JPEG یا PNG انتخاب کن.');
   const success=editor==='avatar'?await cmd.run('/v1/provider/avatar',{method:'POST',body:{media_id:mediaID},version:feed.version}):item?await cmd.run(`/v1/provider/content/${item.id}`,{method:'PATCH',body:{caption,archived:item.archived},version:item.version}):await cmd.run('/v1/provider/content',{method:'POST',body:{media_id:mediaID,kind:editor,caption}});
   if(success)onSaved();
  }catch(e){if(e instanceof Error)setError(e.name==='AbortError'?new Error('نتیجهٔ بارگذاری روشن نیست؛ همان درخواست را بررسی کن.'):e)}finally{uploadLock.current=false;setUploading(false)}
 }
 async function action(kind:'archive'|'delete'|'clear-avatar'){
  let ok=false;
  if(kind==='clear-avatar')ok=await cmd.run('/v1/provider/avatar',{method:'POST',body:{media_id:''},version:feed.version});
  else if(item)ok=await cmd.run(`/v1/provider/content/${item.id}`,{method:kind==='delete'?'DELETE':'PATCH',version:item.version,...(kind==='archive'?{body:{caption:item.caption,archived:!item.archived}}:{})});
  if(ok)onSaved();
 }
 return <Dialog open onOpenChange={open=>{if(!open&&!locked){if(dirty)void submit();else onClose()}}}><DialogContent className="workspace-dialog"><DialogTitle className="dialog-title">{editor==='avatar'?'عکس پروفایل':item?'ویرایش محتوا':editor==='story'?'استوری تازه':'نمونه‌کار تازه'}</DialogTitle><DialogDescription>فقط JPEG یا PNG، تا ۵ مگابایت. عکس‌ها برای صفحهٔ خودت ذخیره می‌شوند.</DialogDescription><div className={error||cmd.error?"autosave-toast autosave-error":undefined}><RequestState error={error??cmd.error}/></div><form onSubmit={e=>{e.preventDefault();void submit()}}><fieldset disabled={locked}>{item||asset?<img className="media-preview" src={`/v1/provider/media/${item?.media_id??asset?.id}`} alt="تصویر انتخاب‌شده"/>:<label>انتخاب عکس<input ref={fileField} type="file" accept="image/jpeg,image/png" onChange={e=>{const chosen=e.target.files?.[0]??null;if(chosen&&chosen.size>5*1024*1024){setError(new Error('حجم عکس باید کمتر از ۵ مگابایت باشد.'));e.target.value='';setFile(null);return}setFile(chosen);setError(null);uploadKey.current='';if(chosen&&editor==='avatar')void submit(chosen)}}/></label>}{editor!=='avatar'?<label>توضیح<textarea ref={field} onBlur={()=>{if(dirty&&(file||item||asset))void submit()}} maxLength={1000} rows={3} value={caption} onChange={e=>setCaption(e.target.value)} placeholder="دربارهٔ این نمونه‌کار بنویس…"/></label>:null}</fieldset>{cmd.unknown||uploadUnknown?<Button type="submit" disabled={uploading||cmd.busy}>بررسی نتیجهٔ همان درخواست</Button>:null}{item&&!locked?<div className="action-row"><Button type="button" variant="outline" onClick={()=>void action('archive')}><Archive size={16}/>{item.archived?'بازگرداندن از بایگانی':'بایگانی'}</Button><Button type="button" variant="outline" onClick={()=>setDeleting(true)}><Trash2 size={16}/>حذف</Button></div>:null}{deleting&&!locked?<div className="delete-confirm"><p>این محتوا از صفحه حذف شود؟</p><Button type="button" onClick={()=>void action('delete')}>تأیید حذف محتوا</Button></div>:null}{editor==='avatar'&&avatar&&!locked?<Button type="button" variant="outline" onClick={()=>void action('clear-avatar')}>حذف عکس پروفایل</Button>:null}{cmd.error&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>onClose(true)}>خواندن نسخهٔ تازه</Button>:null}</form></DialogContent></Dialog>;
}
