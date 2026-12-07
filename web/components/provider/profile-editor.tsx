"use client";
import "@/components/ui/setup-controls.css";
import "./service-portfolio.css";
import { useEffect, useRef, useState } from 'react';
import { Archive, Trash2 } from 'lucide-react';
import type { MediaAsset, MediaFeed, MediaItem, ShopService } from '@/lib/api/contract';
import type { ProviderContext } from './shell';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { LocalFilePreview, MEDIA_FILE_LIMIT, selectedMediaKind, useLocalFilePreview } from '@/components/ui/local-file-preview';
import { commandKey, RequestError } from '@/lib/api/client';
import { useCommand } from './use-command';
import { useLeaveGuard } from './use-leave-guard';

export type ProfileEdit = { kind: 'post' | 'story' | 'avatar'; item: MediaItem | null; initialServiceID?:string };

// Keep the upload and exact-command recovery state mounted until the dialog can
// safely close. None of this editor is needed to read the provider's portfolio.
export function ProfileEditor({ api, feed, edit, services, onClose, onSaved, restoreFocus, confirmPhoto = false }: {
 api: ProviderContext['api']; feed: MediaFeed; edit: ProfileEdit; services: ShopService[]; confirmPhoto?: boolean;
 onClose: (refresh?: boolean) => void; onSaved: () => void; restoreFocus: () => void;
}) {
 const field=useRef<HTMLTextAreaElement>(null),fileField=useRef<HTMLInputElement>(null);
 const keepEditing=useRef<HTMLButtonElement>(null),resumeEditing=useRef(false);
 const editor=edit.kind,item=edit.item;
 const allowVideo=editor!=='avatar' && feed.video_uploads === true;
 const [caption,setCaption]=useState(item?.caption??''),[file,setFile]=useState<File|null>(null),[asset,setAsset]=useState<MediaAsset|null>(null),[uploading,setUploading]=useState(false),[uploadUnknown,setUploadUnknown]=useState(false),[error,setError]=useState<Error|null>(null),[deleting,setDeleting]=useState(false);
 const [discarding,setDiscarding]=useState(false);
 const oldServiceIDs=item?.service_ids??[];
 const [serviceIDs,setServiceIDs]=useState<string[]>(()=>item?.service_ids??(edit.initialServiceID?[edit.initialServiceID]:[]));
 const serviceChanged=serviceIDs.length!==oldServiceIDs.length||serviceIDs.some(id=>!oldServiceIDs.includes(id));
 const linkable=services.filter(service=>!service.archived||oldServiceIDs.includes(service.id));
 const uploadKey=useRef(''),uploadLock=useRef(false),cmd=useCommand(api);
 const dirty=Boolean(file||caption!==(item?.caption??'')||serviceChanged);
 useLeaveGuard(uploading||uploadUnknown||dirty);
 const locked=uploading||cmd.busy||cmd.unknown||uploadUnknown,avatar=feed.avatar_media_id;
 const mediaID=item?.media_id??asset?.id;
 const photoToPreview=file&&!mediaID&&(editor!=='avatar'||confirmPhoto)&&selectedMediaKind(file,allowVideo)==='image'?file:null;
 const localPreview=useLocalFilePreview(photoToPreview);
 const waitForPreview=localPreview!==null&&localPreview.state!=='ready';
 function clearFile(){
  setFile(null);setError(null);uploadKey.current='';
  if(fileField.current)fileField.current.value='';
 }

 useEffect(()=>{if((error||cmd.error)&&!locked&&!discarding)(field.current||fileField.current)?.focus()},[error,cmd.error,locked,discarding]);
 useEffect(()=>{
  if(discarding)keepEditing.current?.focus();
  else if(resumeEditing.current){resumeEditing.current=false;(fileField.current||field.current)?.focus()}
 },[discarding]);
 async function submit(selected=file){
  if(uploadLock.current||cmd.busy||discarding||(!uploadUnknown&&!cmd.unknown&&waitForPreview))return;
  uploadLock.current=true;setUploading(true);setError(null);
  try{
   if(cmd.unknown){if(await cmd.run('/v1/provider/content',{method:'POST'}))onSaved();return}
   let mediaID=item?.media_id??asset?.id;
   if(selected&&!mediaID){
    if(!uploadKey.current)uploadKey.current=commandKey();
    const form=new FormData();form.append('file',selected);
    try{const result=await api.call<MediaAsset>('/v1/provider/media',{method:'POST',body:form,key:uploadKey.current,timeoutMs:30000});setAsset(result);mediaID=result.id;setUploadUnknown(false)}
    catch(e){setUploadUnknown((e instanceof Error&&e.name==='AbortError')||(e instanceof RequestError&&(e.outcomeUnknown||e.code==='command.in_flight')));throw e}
   }
   if(!mediaID)throw new Error(allowVideo ? 'یک عکس یا ویدیوی MP4 انتخاب کن.' : 'یک تصویر JPEG یا PNG انتخاب کن.');
   const success=editor==='avatar'?await cmd.run('/v1/provider/avatar',{method:'POST',body:{media_id:mediaID},version:feed.version}):item?await cmd.run(`/v1/provider/content/${item.id}`,{method:'PATCH',body:{caption,archived:item.archived,...(serviceChanged?{service_ids:serviceIDs}:{})},version:item.version}):await cmd.run('/v1/provider/content',{method:'POST',body:{media_id:mediaID,kind:editor,caption,...(serviceIDs.length?{service_ids:serviceIDs}:{})}});
   if(success)onSaved();
  }catch(e){if(e instanceof Error)setError(e.name==='AbortError'?new Error('نتیجهٔ بارگذاری روشن نیست؛ همان درخواست را بررسی کن.'):e)}finally{uploadLock.current=false;setUploading(false)}
 }
 async function action(kind:'archive'|'delete'|'clear-avatar'){
  let ok=false;
  if(kind==='clear-avatar')ok=await cmd.run('/v1/provider/avatar',{method:'POST',body:{media_id:''},version:feed.version});
  else if(item)ok=await cmd.run(`/v1/provider/content/${item.id}`,{method:kind==='delete'?'DELETE':'PATCH',version:item.version,...(kind==='archive'?{body:{caption:item.caption,archived:!item.archived}}:{})});
  if(ok)onSaved();
 }
 const mediaURL=mediaID ? `/v1/provider/media/${encodeURIComponent(mediaID)}` : undefined;
 const isVideo=(item?.mime??asset?.mime)==='video/mp4';
 return <Dialog open onOpenChange={open=>{
  if (open || locked || uploadLock.current) return;
  // Dismissing an editor is never consent to upload or publish.
  if (dirty) {
   if (discarding) keepEditing.current?.focus();
   else setDiscarding(true);
  } else onClose();
 }}>
  <DialogContent className="workspace-dialog" allowBackdropClose={!dirty && !locked && !deleting && !discarding} onCloseAutoFocus={event => {
   event.preventDefault();
   restoreFocus();
  }}>
   <DialogTitle className="dialog-title">{editor==='avatar'?'عکس پروفایل':item?'ویرایش محتوا':editor==='story'?'استوری تازه':'نمونه‌کار تازه'}</DialogTitle>
   <DialogDescription>{allowVideo ? 'عکس JPEG یا PNG، یا ویدیوی MP4 با کدک H.264 تا ۶۰ ثانیه. حداکثر حجم ۵ مگابایت.' : 'عکس JPEG یا PNG تا ۵ مگابایت.'}</DialogDescription>
   <div className={error||cmd.error?"autosave-toast autosave-error":undefined}><RequestState error={error??cmd.error}/></div>
   {discarding ? <div className="delete-confirm" role="group" aria-label="خروج بدون ذخیره">
    <p>تغییرات ذخیره نشده‌اند. بدون ذخیره خارج می‌شوی؟</p>
    <div className="action-row">
     <Button ref={keepEditing} type="button" variant="outline" onClick={()=>{resumeEditing.current=true;setDiscarding(false)}}>ادامهٔ ویرایش</Button>
     <Button type="button" onClick={()=>onClose()}>دور ریختن تغییرات</Button>
    </div>
   </div> : null}
   <form hidden={discarding} inert={discarding} style={discarding?{display:'none'}:undefined} onSubmit={event=>{event.preventDefault();void submit()}}>
    <fieldset disabled={locked}>
     {editor==='avatar'&&avatar&&!file&&!mediaURL?
      <img key={avatar} className="media-preview" src={`/v1/provider/media/${encodeURIComponent(avatar)}`} alt="عکس فعلی پروفایل" onError={event=>{event.currentTarget.hidden=true}}/>
      :null}
     {mediaURL ? (isVideo
      ? <video className="media-preview" src={mediaURL} aria-label="ویدیوی انتخاب‌شده" playsInline controls preload="metadata"/>
      : <img className="media-preview" src={mediaURL} alt="تصویر انتخاب‌شده"/>)
     : <><label>{allowVideo?'انتخاب عکس یا ویدیو':'انتخاب عکس'}<input ref={fileField} type="file" accept={allowVideo?'image/jpeg,image/png,video/mp4':'image/jpeg,image/png'} onChange={event=>{
      const chosen=event.target.files?.[0]??null;
      if(chosen&&chosen.size>MEDIA_FILE_LIMIT){
       clearFile();setError(new Error('حداکثر حجم فایل ۵ مگابایت است.'));return;
      }
      if(chosen&&(!chosen.size||!selectedMediaKind(chosen,allowVideo))){
       clearFile();setError(new Error(allowVideo?'یک تصویر JPEG یا PNG یا ویدیوی MP4 معتبر انتخاب کن.':'یک تصویر JPEG یا PNG معتبر انتخاب کن.'));return;
      }
      setFile(chosen);setError(null);uploadKey.current='';
      if(chosen&&editor==='avatar'&&!confirmPhoto)void submit(chosen);
     }}/></label>
     {localPreview?<LocalFilePreview preview={localPreview}/>:null}
     {file&&!locked&&(editor!=='avatar'||confirmPhoto)?<div className="action-row"><Button type="button" variant="outline" onClick={()=>{clearFile();fileField.current?.focus()}}>پاک کردن انتخاب</Button></div>:null}
     </>}
     {editor!=='avatar'?<label>توضیح<textarea ref={field} maxLength={1000} rows={3} value={caption} onChange={event=>setCaption(event.target.value)} placeholder="دربارهٔ این محتوا بنویس…"/></label>:null}
     {editor==='post'&&linkable.length ? <fieldset className="portfolio-service-picks"><legend>خدمات مرتبط</legend><p className="control-help">این نمونه‌کار هم در صفحهٔ پست‌ها می‌ماند و هم زیر هر خدمتی که انتخاب کنی دیده می‌شود.</p>
      {linkable.map(service=><label key={service.id}><input type="checkbox" checked={serviceIDs.includes(service.id)} disabled={(service.archived||item?.archived)&&!oldServiceIDs.includes(service.id)} onChange={event=>setServiceIDs(ids=>event.target.checked?[...ids,service.id]:ids.filter(id=>id!==service.id))}/>{service.name}{service.archived?' (بایگانی)':''}</label>)}
     </fieldset> : null}
    </fieldset>
    {cmd.unknown||uploadUnknown
     ? <Button type="submit" disabled={uploading||cmd.busy}>بررسی نتیجهٔ همان درخواست</Button>
     : dirty&&(editor!=='avatar'||confirmPhoto) ? <Button type="submit" disabled={locked||waitForPreview||(!file&&!mediaID)}>{editor==='avatar'?'ذخیرهٔ عکس پروفایل':'ذخیره'}</Button> : null}
    {item&&!locked?<div className="action-row"><Button type="button" variant="outline" onClick={()=>void action('archive')}><Archive size={16}/>{item.archived?'بازگرداندن از بایگانی':'بایگانی'}</Button><Button type="button" variant="outline" onClick={()=>setDeleting(true)}><Trash2 size={16}/>حذف</Button></div>:null}
    {deleting&&!locked?<div className="delete-confirm"><p>این محتوا از صفحه حذف شود؟</p><Button type="button" onClick={()=>void action('delete')}>تأیید حذف محتوا</Button></div>:null}
    {editor==='avatar'&&avatar&&!locked&&!file?<Button type="button" variant="outline" onClick={()=>void action('clear-avatar')}>حذف عکس پروفایل</Button>:null}
    {cmd.error&&!cmd.unknown?<Button type="button" variant="outline" onClick={()=>onClose(true)}>خواندن نسخهٔ تازه</Button>:null}
   </form>
  </DialogContent>
 </Dialog>;
}
