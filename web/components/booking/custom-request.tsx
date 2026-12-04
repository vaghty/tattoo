"use client";
import { useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import { ArrowRight, Camera, Mic, Paperclip, Video, X } from 'lucide-react';
import { useSession } from '@/components/auth/session-provider';
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { ThemeToggle } from '@/components/ui/theme-toggle';
import { commandKey, createClient, RequestError } from '@/lib/api/client';
import type { BookingRequestCommand, Workspace } from '@/lib/api/contract';
import { platformURL, publicProfileURL } from '@/lib/public-site';
import { CustomerAuth } from './customer-auth';
import './request-experience.css';

const MAX_FILES=5, MAX_BYTES=5*1024*1024, MAX_VOICE_MS=60_000;
const audioTypes=['audio/webm;codecs=opus','audio/mp4','audio/ogg;codecs=opus'];

type Attempt={key:string;body:FormData;actor:string};

export function CustomBookingRequest({handle}:{handle:string}){
 const router=useRouter();
 const {session,status,profile,suspended,error:accountError}=useSession('customer');
 const [shop,setShop]=useState<Workspace|null>(null),[readError,setReadError]=useState<Error|null>(null),[load,setLoad]=useState(0);
 const [note,setNote]=useState(''),[files,setFiles]=useState<File[]>([]),[verify,setVerify]=useState(false);
 const [busy,setBusy]=useState(false),[uncertain,setUncertain]=useState(false),[error,setError]=useState<Error|null>(null);
 const [recording,setRecording]=useState<'off'|'starting'|'on'>('off');
 const attempt=useRef<Attempt|null>(null),lock=useRef(false),account=useRef(''),epoch=useRef(0);
 const microphone=useRef<MediaStream|null>(null),recorder=useRef<MediaRecorder|null>(null);
 const microphoneTimer=useRef<ReturnType<typeof setTimeout>|null>(null);
 const active=useRef(true);
 useLeaveGuard(busy||uncertain);
 useEffect(()=>{void session.ensure()},[session]);
 useEffect(()=>{
  if(status==='unknown'||suspended)return;
  const next=profile?.id??'';
  if(account.current && account.current!==next){
   // Drafts from one authenticated account may never submit as another.
   setNote('');setFiles([]);setError(null);setUncertain(false);attempt.current=null;
   epoch.current++;
   if(microphoneTimer.current)clearTimeout(microphoneTimer.current);
   if(recorder.current?.state==='recording')recorder.current.stop();
   microphone.current?.getTracks().forEach(track=>track.stop());
   microphone.current=null;recorder.current=null;setRecording('off');
  }
  account.current=next;
 },[status,profile?.id,suspended]);
 useEffect(()=>{
  if(!handle){setReadError(new Error('ابتدا صفحهٔ کسب‌وکار را باز کن.'));return}
  const api=createClient(), controller=new AbortController();
  setReadError(null);setShop(null);
  void api.request<Workspace>('/v1/public/businesses/'+encodeURIComponent(handle),{signal:controller.signal})
   .then(w=>{if(!controller.signal.aborted)setShop(w)})
   .catch(err=>{if(!controller.signal.aborted&&err instanceof Error)setReadError(err)});
  return()=>{controller.abort();api.dispose()};
 },[handle,load]);
 useEffect(()=>{
  active.current=true;
  const stopInBackground=()=>{if(document.hidden&&recorder.current?.state==='recording')recorder.current.stop()};
  document.addEventListener('visibilitychange',stopInBackground);
  return()=>{
   document.removeEventListener('visibilitychange',stopInBackground);
   active.current=false;epoch.current++;
   if(microphoneTimer.current)clearTimeout(microphoneTimer.current);
   if(recorder.current?.state==='recording')recorder.current.stop();
   microphone.current?.getTracks().forEach(track=>track.stop());
  };
 },[]);

 function addFiles(incoming:File[]){
  if(!incoming.length)return;
  setError(null);
  const next=[...files,...incoming];
  if(next.length>MAX_FILES||next.some(file=>file.size===0)||next.reduce((n,f)=>n+f.size,0)>MAX_BYTES){
   setError(new Error('حداکثر ۵ فایل، مجموعاً تا ۵ مگابایت می‌توانی پیوست کنی.'));return;
  }
  setFiles(next);
 }

 async function voice(){
  if(recording==='on'){if(recorder.current?.state==='recording')recorder.current.stop();return;}
  if(recording!=='off')return;
  if(!navigator.mediaDevices?.getUserMedia||typeof MediaRecorder==='undefined'){
   setError(new Error('ضبط مستقیم در این مرورگر در دسترس نیست؛ فایل صوتی را پیوست کن.'));return
  }
  setError(null);setRecording('starting');
  const current=++epoch.current;
  let input:MediaStream|null=null;
  try {
   input=await navigator.mediaDevices.getUserMedia({audio:true});
   if(!active.current||current!==epoch.current){input.getTracks().forEach(track=>track.stop());return}
   microphone.current=input;
   const mime=audioTypes.find(type=>MediaRecorder.isTypeSupported(type));
   const media=new MediaRecorder(input,mime?{mimeType:mime,audioBitsPerSecond:64000}:undefined);
   recorder.current=media;
   const chunks:Blob[]=[];
   let failed=false;
   media.ondataavailable=event=>{if(event.data.size)chunks.push(event.data)};
   media.onerror=()=>{
    failed=true;
    if(active.current&&current===epoch.current)setError(new Error('ضبط متوقف شد. می‌توانی یک فایل صوتی پیوست کنی.'));
    if(media.state==='recording')media.stop();
    else {input?.getTracks().forEach(track=>track.stop());if(active.current&&current===epoch.current)setRecording('off')}
   };
   media.onstop=()=>{
    if(microphoneTimer.current)clearTimeout(microphoneTimer.current);
    input?.getTracks().forEach(track=>track.stop());
    if(!active.current||current!==epoch.current)return;
    microphone.current=null;recorder.current=null;setRecording('off');
    const type=media.mimeType||chunks[0]?.type||'audio/webm';
    if(!failed&&chunks.length){
     const ext=type.includes('mp4')?'m4a':type.includes('ogg')?'ogg':'webm';
     addFiles([new File(chunks,'voice.'+ext,{type})]);
    }
   };
   media.start(1000);setRecording('on');
   microphoneTimer.current=setTimeout(()=>{if(media.state==='recording')media.stop()},MAX_VOICE_MS);
  } catch {
   input?.getTracks().forEach(track=>track.stop());
   if(!active.current||current!==epoch.current)return;
   setRecording('off');setError(new Error('میکروفن در دسترس نیست. از دکمهٔ پیوست فایل صوتی استفاده کن.'));
  }
 }

 async function submit(){
  if(lock.current||suspended||!shop||!note.trim()||recording!=='off')return;
  if(status!=='authenticated'||!profile?.name.trim()){
   setVerify(true);return;
  }
  if(attempt.current&&attempt.current.actor!==profile.id)return;
  if(!attempt.current){
   const body=new FormData();
   body.set('username',handle);
   body.set('note',note.trim());
   for(const file of files)body.append('attachment',file,'attachment');
   attempt.current={key:commandKey(),body,actor:profile.id};
  }
  const action=attempt.current;
  lock.current=true;setBusy(true);setError(null);
  try{
   const result=await session.api.call<BookingRequestCommand>('/v1/customer/booking-requests/custom',{method:'POST',body:action.body,key:action.key,timeoutMs:65_000});
   if(account.current!==action.actor||!active.current)return;
   if(!result.id)throw new RequestError(502,{code:'request.invalid_response',message:'نتیجهٔ ثبت روشن نیست. همان درخواست را دوباره بررسی کن.',request_id:''},null,true);
   attempt.current=null;setUncertain(false);
   router.replace('/booking/?request='+encodeURIComponent(result.id));
  }catch(err){
   if(account.current!==action.actor||!active.current)return;
   const unknown=err instanceof RequestError&&(err.outcomeUnknown||err.code==='command.in_flight');
   setUncertain(unknown);
   if(!unknown)attempt.current=null;
   setError(err instanceof Error?err:new Error('ثبت درخواست انجام نشد.'));
  }finally{lock.current=false;if(active.current)setBusy(false)}
 }

 const editingBlocked=busy||uncertain||recording!=='off';
 const picker=(label:string,accept:string,icon:React.ReactNode,capture?:'environment')=><label className="custom-file-picker">{icon}<span>{label}</span>
  <input type="file" accept={accept} capture={capture} multiple={!capture} disabled={editingBlocked||files.length>=MAX_FILES} onChange={event=>{addFiles(Array.from(event.target.files??[]));event.target.value=''}}/>
 </label>;
 return <div className="client-surface booking-surface customer-checkout" data-private-surface="">
  <header className="booking-header"><div className="client-topbar">
   <a href={handle?publicProfileURL(handle):platformURL('/discover/')}><ArrowRight size={17} aria-hidden="true"/> کسب‌وکار</a><ThemeToggle/>
  </div></header>
  <main id="main" className="booking-main">
   <section className="booking-content handshake-panel" aria-labelledby="custom-booking-title">
    <h1 id="custom-booking-title">درخواست سرویس اختصاصی</h1>
    {shop&&<><p>{shop.document.name}</p><p>بگو چه کاری می‌خواهی. کسب‌وکار قیمت و مدت را پیشنهاد می‌دهد؛ الان نه زمانی رزرو می‌شود، نه پرداختی انجام می‌دهی.</p></>}
    <RequestState error={readError||accountError} pending={!shop&&!readError} retry={()=>{setLoad(v=>v+1);void session.ensure(true)}}/>
    {shop&&(verify?<div>
     <CustomerAuth autoContinueKnownName onReady={()=>{setVerify(false);void session.ensure(true)}}/>
     <Button type="button" variant="outline" onClick={()=>setVerify(false)}>بازگشت به درخواست</Button>
    </div>:<form className="custom-request-form" onSubmit={event=>{event.preventDefault();void submit()}}>
     <label>توضیحات درخواست<textarea required rows={5} maxLength={2000} value={note} onChange={e=>setNote(e.target.value)} disabled={editingBlocked} placeholder="مثلاً طرح تتو، اندازه، محل و سبک دلخواه"/></label>
     <details className="custom-attach">
      <summary>عکس، ویدیو یا ویس (اختیاری){files.length>0&&' · '+files.length.toLocaleString('fa-IR')}</summary>
      <p>فقط شما و همین کسب‌وکار پیوست‌ها را می‌بینید. تا ۵ فایل، مجموعاً ۵ مگابایت؛ ویدیو و ویس کوتاه.</p>
      <div className="custom-file-options">
       {picker('پیوست فایل','.jpg,.jpeg,.png,.mp4,.mov,.m4a,.mp3,.ogg,.webm,.wav',<Paperclip size={17} aria-hidden="true"/>)}
       {picker('گرفتن عکس','image/*',<Camera size={17} aria-hidden="true"/>,'environment')}
       {picker('گرفتن ویدیو','video/*',<Video size={17} aria-hidden="true"/>,'environment')}
       <Button type="button" variant="outline" onClick={()=>void voice()} disabled={busy||uncertain||recording==='starting'||files.length>=MAX_FILES}><Mic size={17} aria-hidden="true"/>
        {recording==='on'?'پایان ضبط':recording==='starting'?'در انتظار دسترسی…':'ضبط ویس'}
       </Button>
      </div>
      {recording==='on'&&<p role="status">در حال ضبط. تا ۶۰ ثانیه.</p>}
      {files.length>0&&<ul className="custom-file-list">{files.map((file,i)=><li key={i}>
       <bdi>{file.name}</bdi><button type="button" className="text-action" aria-label={'حذف '+file.name} disabled={editingBlocked} onClick={()=>setFiles(current=>current.filter((_,index)=>index!==i))}><X size={15} aria-hidden="true"/>حذف</button>
      </li>)}</ul>}
     </details>
     <RequestState error={error} retry={uncertain?()=>void submit():undefined}/>
     <Button type="submit" disabled={editingBlocked||!note.trim()||status==='unknown'||status==='error'||suspended}>{busy?'در حال ارسال…':profile?.name.trim()?'ارسال درخواست':'ادامه و تأیید شماره'}</Button>
    </form>)}
   </section>
  </main>
 </div>;
}
