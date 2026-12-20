"use client";
import { recoveryError, requireCommandId } from './command-result';
import { useCallback, useEffect, useId, useRef, useState, type MouseEvent, type ReactNode } from 'react';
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
import './custom-request-media.css';

// These limits mirror the request parser; the server still verifies all bytes and types.
const MAX_FILES = 5, MIB = 1024 * 1024, MAX_BYTES = 5 * MIB, MAX_VOICE_MS = 60_000;
const STOP_GRACE_MS = 3000;
const sizes = new Intl.NumberFormat('fa-IR', { maximumFractionDigits: 2 });
const cameraFallback = 'دوربین فایلی برنگرداند. عکس یا ویدیو را از فایل‌های گوشی پیوست کن یا فقط توضیح بفرست.';
const interruptedVoice = 'ضبط قطع شد و فایل صوتی اضافه نشد. دوباره ضبط کن یا فایل صوتی را پیوست کن.';
const audioTypes=['audio/webm;codecs=opus','audio/mp4','audio/ogg;codecs=opus'];

type Attempt={key:string;body:FormData;actor:string};
type Attachment = { id: number; file: File };
type MediaFeedback = { kind: 'error' | 'notice'; message: string; requestID?: string };
type VoiceState = 'off' | 'starting' | 'on' | 'finishing';
type VoiceRun = {
  stream?: MediaStream;
  recorder?: MediaRecorder;
  trackEnded?: () => void;
  timer?: ReturnType<typeof setTimeout>;
  finishTimer?: ReturnType<typeof setTimeout>;
  finishing: boolean;
};

function sizeLabel(bytes: number) {
  return bytes >= MIB ? sizes.format(bytes / MIB) + ' مگابایت' : sizes.format(bytes / 1024) + ' کیلوبایت';
}

function attachmentError(incoming: File[], count: number, bytes: number) {
  if (incoming.some(file => !file.size)) return 'یکی از فایل‌ها خالی است. فایل دیگری را انتخاب کن.';
  if (incoming.length + count > MAX_FILES) return 'حداکثر ۵ فایل می‌توانی پیوست کنی. فایل‌های کمتری انتخاب کن یا یکی از فایل‌های فعلی را حذف کن.';
  if (incoming.some(file => file.size > MAX_BYTES)) return 'حجم یکی از فایل‌ها بیشتر از ۵ مگابایت است. فایل کوچک‌تر یا ویدیوی کوتاه‌تری انتخاب کن.';
  if (incoming.reduce((sum, file) => sum + file.size, bytes) > MAX_BYTES) return 'مجموع حجم فایل‌ها بیشتر از ۵ مگابایت می‌شود. یکی را حذف کن یا فایل کوچک‌تری انتخاب کن.';
  return '';
}

function stopTracks(stream?: MediaStream) {
  stream?.getTracks().forEach(track => track.stop());
}

/** Some mobile pickers dismiss without an event; always show the manual-file fallback. */
function useCaptureCancellation(notify: () => void) {
  return useCallback((input: HTMLInputElement | null) => {
    if (!input) return;
    input.addEventListener('cancel', notify);
    return () => input.removeEventListener('cancel', notify);
  }, [notify]);
}

export function CustomBookingRequest({handle}:{handle:string}){
 return <RequestDraft key={handle} handle={handle}/>;
}

function RequestDraft({handle}:{handle:string}){
 const [draftOwner,setDraftOwner]=useState('');
 const previousShop=useRef<Workspace|null>(null);

 const router=useRouter();
 const {session,status,profile,suspended,error:accountError}=useSession('customer');
 const [shop,setShop]=useState<Workspace|null>(null),[readError,setReadError]=useState<Error|null>(null),[load,setLoad]=useState(0);
 const [answers,setAnswers]=useState<Record<string,string>>({});
 const form=shop?.document.studio_form;
 const [preview,setPreview]=useState<{file:File;url:string}|null>(null);
 const [note,setNote]=useState(''),[files,setFiles]=useState<Attachment[]>([]),[verify,setVerify]=useState(false);
 const [busy,setBusy]=useState(false),[uncertain,setUncertain]=useState(false),[error,setError]=useState<Error|null>(null);
 const [mediaFeedback, setMediaFeedback] = useState<MediaFeedback | null>(null);
 useEffect(()=>{
  const file=files[0]?.file;
  if(!form||!file||verify||suspended){setPreview(null);return}
  const url=URL.createObjectURL(file);
  setPreview({file,url});
  return ()=>URL.revokeObjectURL(url);
 },[files,form,verify,suspended]);
 const [attachmentsOpen, setAttachmentsOpen] = useState(false);
 const [recording, setRecording] = useState<VoiceState>('off');
 const completed=useRef(false);
 const attempt=useRef<Attempt|null>(null),lock=useRef(false),account=useRef('');
 const tape = useRef<VoiceRun | null>(null);
 const currentFiles = useRef<Attachment[]>([]), nextFileID = useRef(0);
 const details = useRef<HTMLDetailsElement>(null), summary = useRef<HTMLElement>(null);
 const micButton = useRef<HTMLButtonElement>(null), cancelButton = useRef<HTMLButtonElement>(null);
 const moveMicFocus = useRef(false), restoreMicFocus = useRef(false);
 const id = useId();
 const active=useRef(true);
 const releaseVoice = useCallback((run: VoiceRun) => {
  if (tape.current !== run) return;
  // Retire the run before listeners/stop can dispatch another event.
  tape.current = null;
  clearTimeout(run.timer);
  clearTimeout(run.finishTimer);
  if (run.recorder) {
   run.recorder.onstop = run.recorder.onerror = run.recorder.ondataavailable = null;
   // An interrupted device can already be stopped by the OS.
   try { if (run.recorder.state !== 'inactive') run.recorder.stop(); } catch { /* tracks still stop below */ }
  }
  const ended = run.trackEnded;
  if (ended) run.stream?.getTracks().forEach(track => track.removeEventListener('ended', ended));
  stopTracks(run.stream);
 }, []);
 const endVoice = useCallback((run: VoiceRun, feedback?: MediaFeedback) => {
  if (tape.current !== run) return;
  restoreMicFocus.current ||= document.activeElement === cancelButton.current || document.activeElement === micButton.current;
  moveMicFocus.current = false;
  releaseVoice(run);
  setRecording('off');
  if (feedback) setMediaFeedback(feedback);
 }, [releaseVoice]);
 const captureRef = useCaptureCancellation(useCallback(() => {
  setMediaFeedback({ kind: 'notice', message: cameraFallback });
 }, []));
 useLeaveGuard(busy||uncertain);
 useEffect(()=>{void session.ensure()},[session]);
 useEffect(()=>{
  if(status==='unknown'||suspended)return;
  const next=profile?.id??'';
  if(account.current && account.current!==next){
   completed.current=false;
   // Drafts from one authenticated account may never submit as another.
   setAnswers({});setNote('');setFiles([]);setError(null);setUncertain(false);attempt.current=null;
   currentFiles.current = [];
   moveMicFocus.current = restoreMicFocus.current = false;
   if (tape.current) releaseVoice(tape.current);
   setRecording('off');setMediaFeedback(null);
  }
  account.current=next;setDraftOwner(next);
 },[status,profile?.id,suspended,releaseVoice]);
 useEffect(()=>{
  if(!handle){setReadError(new Error('ابتدا صفحهٔ کسب‌وکار را باز کن.'));return}
  const api=createClient(), controller=new AbortController();
  setReadError(null);setShop(null);
  void api.request<Workspace>('/v1/public/businesses/'+encodeURIComponent(handle),{signal:controller.signal})
    .then(w=>{
    if(controller.signal.aborted)return;
    const old=previousShop.current;
    const next=w.document.studio_form;
    if(w.published===false || w.username!==handle || (w.business_type!==undefined && !['salon','tattoo'].includes(w.business_type))){
     setReadError(new Error('این صفحه برای ثبت درخواست در دسترس نیست.'));
     return;
    }
    if(w.business_type==='tattoo' && (!next?.confirmed||!Array.isArray(next.questions))){
     setReadError(new Error('پرسش‌های استودیو در دسترس نیست. دوباره تلاش کن.'));
     return;
    }
    if(old && (old.id!==w.id || old.business_type!==w.business_type || Boolean(next)!==Boolean(old.document.studio_form))){
     setNote('');setAnswers({});updateFiles([]);setMediaFeedback(null);attempt.current=null;setUncertain(false);
    }else if(old?.document.studio_form && next){
     const prior=old.document.studio_form.questions;
     setAnswers(values=>Object.fromEntries(next.questions.flatMap(q=>{
      const answer=values[q.id];
      const same=prior.some(p=>p.id===q.id&&p.kind===q.kind&&p.label===q.label);
      return same&&answer&&(q.kind!=='choice'||q.choices?.includes(answer))?[[q.id,answer]]:[];
     })));
     setMediaFeedback({kind:'notice',message:'پرسش‌ها تغییر کرده‌اند. پاسخ‌ها را بررسی کن و دوباره بفرست.'});
    }
    previousShop.current=w;
    setShop(w);
   })
   .catch(err=>{if(!controller.signal.aborted&&err instanceof Error)setReadError(err)});
  return()=>{controller.abort();api.dispose()};
 },[handle,load]);
 useEffect(() => {
  active.current = true;
  const stopInBackground = () => {
   const run = tape.current;
   // A permission sheet may briefly hide the browser. Do not record at all
   // while the page is hidden, and do not silently attach a partial recording.
   if (document.hidden && run?.recorder && !run.finishing) {
    endVoice(run, { kind: 'error', message: interruptedVoice });
   }
  };
  document.addEventListener('visibilitychange', stopInBackground);
  return () => {
   document.removeEventListener('visibilitychange', stopInBackground);
   active.current = false;
   if (tape.current) releaseVoice(tape.current);
  };
 }, [endVoice, releaseVoice]);
 useEffect(() => {
  if (recording === 'starting' && moveMicFocus.current) {
   moveMicFocus.current = false;
   if (document.activeElement === micButton.current || document.activeElement === document.body) cancelButton.current?.focus();
  }
  if (recording === 'off' && restoreMicFocus.current) {
   restoreMicFocus.current = false;
   if (details.current?.open && (document.activeElement === document.body || document.activeElement === cancelButton.current)) {
    if (micButton.current?.disabled) summary.current?.focus();
    else micButton.current?.focus();
   }
  }
 }, [recording]);

 function updateFiles(next: Attachment[]) {
  currentFiles.current = next;
  setFiles(next);
 }

 function addFiles(incoming: File[]) {
  if (!incoming.length) return;
  const prev = currentFiles.current;
  const message = attachmentError(incoming, prev.length, prev.reduce((sum, item) => sum + item.file.size, 0));
  if (message) {
   setMediaFeedback({ kind: 'error', message: message + ' انتخاب تازه اضافه نشد.' });
   return;
  }
  updateFiles([...prev, ...incoming.map(file => ({ id: ++nextFileID.current, file }))]);
  setMediaFeedback(null);
 }

 function removeFile(attachment: Attachment, event: MouseEvent<HTMLButtonElement>) {
  const button = event.currentTarget;
  const row = button.closest('li');
  if (document.activeElement === button) {
   const next = row?.nextElementSibling?.querySelector('button') ?? row?.previousElementSibling?.querySelector('button');
   (next ?? summary.current)?.focus();
  }
  updateFiles(currentFiles.current.filter(item => item.id !== attachment.id));
  setMediaFeedback(null);
 }

 function finishVoice(run: VoiceRun) {
  const media = run.recorder;
  if (tape.current !== run || run.finishing || !media) return;
  if (media.state === 'inactive') {
   endVoice(run, { kind: 'error', message: interruptedVoice });
   return;
  }
  run.finishing = true;
  restoreMicFocus.current ||= document.activeElement === cancelButton.current || document.activeElement === micButton.current;
  setRecording('finishing');
  clearTimeout(run.timer);
  run.finishTimer = setTimeout(() => endVoice(run, { kind: 'error', message: interruptedVoice }), STOP_GRACE_MS);
  try { media.stop(); } catch { endVoice(run, { kind: 'error', message: interruptedVoice }); }
 }

 async function voice() {
  const live = tape.current;
  if (live) { if (recording === 'on') finishVoice(live); return; }
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder !== 'function') {
   setMediaFeedback({ kind: 'error', message: 'در این مرورگر نمی‌شود مستقیم ضبط کرد. یک فایل صوتی را پیوست کن یا فقط توضیح بفرست.' });
   return;
  }
  const run: VoiceRun = { finishing: false };
  tape.current = run;
  setMediaFeedback(null);
  moveMicFocus.current = document.activeElement === micButton.current;
  setRecording('starting');
  try {
   const input = await navigator.mediaDevices.getUserMedia({ audio: true });
   if (tape.current !== run) { stopTracks(input); return; }
   run.stream = input;
   if (document.hidden || !input.getAudioTracks().some(track => track.readyState === 'live')) {
    endVoice(run, { kind: 'error', message: interruptedVoice });
    return;
   }
   const mime = audioTypes.find(type => MediaRecorder.isTypeSupported?.(type));
   const media = new MediaRecorder(input, mime ? { mimeType: mime, audioBitsPerSecond: 64000 } : undefined);
   run.recorder = media;
   const chunks: Blob[] = [];
   const remaining = MAX_BYTES - currentFiles.current.reduce((sum, item) => sum + item.file.size, 0);
   let bytes = 0;
   const onTrackEnded = () => {
    if (!run.finishing) endVoice(run, { kind: 'error', message: interruptedVoice });
   };
   run.trackEnded = onTrackEnded;
   input.getTracks().forEach(track => track.addEventListener('ended', onTrackEnded));
   media.ondataavailable = event => {
    if (tape.current !== run || !event.data.size) return;
    bytes += event.data.size;
    if (bytes > remaining) {
     endVoice(run, { kind: 'error', message: 'برای این ویس جا نیست. یکی از پیوست‌ها را حذف کن یا کوتاه‌تر ضبط کن.' });
     return;
    }
    chunks.push(event.data);
   };
   media.onerror = () => endVoice(run, { kind: 'error', message: interruptedVoice });
   media.onstop = () => {
    if (tape.current !== run) return;
    if (!run.finishing) { endVoice(run, { kind: 'error', message: interruptedVoice }); return; }
    if (!chunks.length) {
     endVoice(run, { kind: 'error', message: 'صدایی ثبت نشد. دوباره ضبط کن یا یک فایل صوتی را پیوست کن.' });
     return;
    }
    const type = media.mimeType || chunks[0].type || 'audio/webm';
    const ext = type.includes('mp4') ? 'm4a' : type.includes('ogg') ? 'ogg' : 'webm';
    endVoice(run);
    addFiles([new File(chunks, 'voice.' + ext, { type })]);
   };
   media.start(1000);
   if (tape.current !== run) return;
   setRecording('on');
   run.timer = setTimeout(() => finishVoice(run), MAX_VOICE_MS);
  } catch (cause) {
   const denied = cause instanceof Error && ['NotAllowedError', 'PermissionDeniedError', 'SecurityError'].includes(cause.name);
   endVoice(run, { kind: 'error', message: denied
    ? 'اجازهٔ میکروفون داده نشد. یک فایل صوتی را پیوست کن یا فقط توضیح بفرست.'
    : 'میکروفون در دسترس نیست یا ضبط شروع نشد. یک فایل صوتی را پیوست کن یا فقط توضیح بفرست.' });
  }
 }

 async function submit(){
  if(completed.current||lock.current||suspended||!shop||!note.trim()||recording!=='off')return;
  if(form && currentFiles.current.length!==1)return;
  if(status!=='authenticated'||!profile?.name.trim()){
   setVerify(true);return;
  }
  if(attempt.current&&attempt.current.actor!==profile.id)return;
  if(!attempt.current){
   const body=new FormData();
   body.set('username',handle);
   body.set('note',note.trim());
   if(form)body.set('brief',JSON.stringify({version:form.version,answers}));
   for(const {file} of currentFiles.current)body.append('attachment',file,'attachment');
   attempt.current={key:commandKey(),body,actor:profile.id};
  }
  const action=attempt.current;
  lock.current=true;setBusy(true);setError(null);setMediaFeedback(null);
  try{
   const result=await session.api.call<BookingRequestCommand>('/v1/customer/booking-requests/custom',{method:'POST',body:action.body,key:action.key,timeoutMs:65_000});
   if(account.current!==action.actor||attempt.current!==action||!active.current)return;
   requireCommandId(result?.id);
   completed.current=true;
   attempt.current=null;setUncertain(false);
   router.replace('/booking/?request='+encodeURIComponent(result.id));
  }catch(cause){
   const err=recoveryError(cause,uncertain);
   if(account.current!==action.actor||attempt.current!==action||!active.current)return;
   const unknown=err instanceof RequestError&&(err.outcomeUnknown||err.code==='command.in_flight');
   setUncertain(unknown);
   if(!unknown)attempt.current=null;
   if(!unknown&&form&&err instanceof RequestError&&err.code==='shop.version_conflict'){
    setLoad(v=>v+1);return;
   }
   if (!unknown && err instanceof RequestError && (err.code === 'booking_request.attachment_invalid' || err.status === 413)) {
    const message = err.status === 413
     ? 'حجم پیوست‌ها پذیرفته نشد. یکی را حذف کن یا فایل کوچک‌تری انتخاب کن.'
     : 'یکی از پیوست‌ها پذیرفته نشد. آن را حذف کن و عکس JPEG/PNG، ویدیوی کوتاه MP4 یا فایل صوتی معتبر انتخاب کن.';
    if(form){
     updateFiles([]);
     setMediaFeedback({kind:'error',message:'تصویر پذیرفته نشد. یک تصویر PNG یا JPEG تا ۵ مگابایت انتخاب کن.'});return;
    }
    if (details.current) details.current.open = true;
    setAttachmentsOpen(true);
    setMediaFeedback({ kind: 'error', message, requestID: err.requestID });
    summary.current?.focus();
   } else setError(err instanceof Error?err:new Error('ثبت درخواست انجام نشد.'));
  }finally{lock.current=false;if(active.current)setBusy(false)}
 }

 const editingBlocked=completed.current||busy||uncertain||recording!=='off';
 const usedBytes = files.reduce((sum, item) => sum + item.file.size, 0);
 const atCapacity = files.length >= MAX_FILES || usedBytes >= MAX_BYTES;
 const mediaDescription = [id + '-limits', id + '-quota', mediaFeedback && id + '-media-feedback'].filter(Boolean).join(' ');
 // Keep feedback close to the pickers, or next to the disclosure if closed.
 const mediaMessage = mediaFeedback && <div id={id + '-media-feedback'} role={mediaFeedback.kind === 'error' ? 'alert' : 'status'}
  className={'custom-media-feedback ' + mediaFeedback.kind}>
  {mediaFeedback.message}{mediaFeedback.requestID && <small>شناسهٔ پیگیری: <bdi>{mediaFeedback.requestID}</bdi></small>}
 </div>;
 const picker=(label:string,accept:string,icon:ReactNode,capture?:'environment')=><label className="custom-file-picker">{icon}<span>{label}</span>
  <input
   ref={capture ? captureRef : undefined} type="file" accept={accept} capture={capture} multiple={!capture}
   aria-describedby={mediaDescription} disabled={editingBlocked || atCapacity}
   onChange={event => {
    const incoming = Array.from(event.currentTarget.files ?? []);
    event.currentTarget.value = '';
    if (capture && !incoming.length) setMediaFeedback({ kind: 'notice', message: cameraFallback });
    else addFiles(incoming);
   }}
  />
 </label>;
 return <div className="client-surface booking-surface customer-checkout" data-private-surface="">
  <header className="booking-header"><div className="client-topbar">
   <a href={handle?publicProfileURL(handle):platformURL('/discover/')}><ArrowRight size={17} aria-hidden="true"/> کسب‌وکار</a><ThemeToggle/>
  </div></header>
  <main id="main" className="booking-main">
   <section className="booking-content handshake-panel" aria-labelledby="custom-booking-title">
    <h1 id="custom-booking-title">{form?'ارسال طرح':'درخواست اختصاصی'}</h1>
    {shop&&<><p>{shop.document.name}</p><p>زمان و مدت پیشنهادی را بررسی کن. نوبت پس از تأیید تو ثبت می‌شود.</p></>}
    <RequestState error={readError||accountError} pending={!shop&&!readError} retry={()=>{setLoad(v=>v+1);void session.ensure(true)}}/>
    {shop&&draftOwner&&(suspended||status==='unknown'||status==='error'||draftOwner!==profile?.id)
     ? <p role="status">برای نمایش درخواست خصوصی، حساب را دوباره بررسی می‌کنیم.</p>
     : shop&&(verify?<div>
     <CustomerAuth autoContinueKnownName onReady={()=>{setVerify(false);void session.ensure(true)}}/>
     <Button type="button" variant="outline" onClick={()=>setVerify(false)}>بازگشت به درخواست</Button>
    </div>:<form autoComplete="off" className="custom-request-form" onSubmit={event=>{event.preventDefault();void submit()}}>
     <div className="custom-request-description"><label htmlFor={id + '-note'}>توضیحات درخواست</label>
      <textarea id={id + '-note'} required rows={5} maxLength={2000} value={note} onChange={e=>setNote(e.target.value)} disabled={editingBlocked} placeholder="روزها و ساعت‌های مناسب برای شما"/>
     </div>
     {form?<fieldset disabled={editingBlocked} className="studio-brief">
       <legend>تصویر مرجع طرح</legend>
       <p id={id+'-privacy'}>تصویر و پاسخ‌ها را برای بررسی به «{shop.document.name}» می‌فرستی. این اطلاعات در نمونه‌کارهای عمومی نمایش داده نمی‌شوند.</p>
       <label className="custom-file-picker"><Paperclip size={18} aria-hidden="true"/><span>{files.length?'جایگزینی تصویر طرح':'انتخاب تصویر طرح یا نمونه'}</span>
       <input id={id+'-reference'} type="file" accept="image/png,image/jpeg" required={!files.length}
        aria-describedby={id+'-privacy '+id+'-reference-help'} onChange={e=>{
        const file=e.target.files?.[0];if(!file)return;
        e.target.value='';
        if(!['image/jpeg','image/png'].includes(file.type)||attachmentError([file],0,0)){
         setMediaFeedback({kind:'error',message:'یک تصویر PNG یا JPEG تا ۵ مگابایت انتخاب کن.'});return;
        }
        updateFiles([]);addFiles([file]);
       }}/></label>
       <small id={id+'-reference-help'}>تصویر خصوصی و الزامی است. یک عکس PNG یا JPEG تا ۵ مگابایت انتخاب کن.</small>
       {preview&&preview.file===files[0]?.file&&!suspended&&<img src={preview.url} alt="پیش‌نمایش خصوصی" />}
       {files.length>0&&<Button type="button" variant="outline" onClick={()=>{
        updateFiles([]);
        setMediaFeedback({kind:'notice',message:'تصویر حذف شد. برای ارسال، تصویر دیگری انتخاب کن.'});
        document.getElementById(id+'-reference')?.focus();
       }}>حذف تصویر طرح</Button>}
       {form.questions.map(q=>{
        const props={required:q.required,value:answers[q.id]??'',onChange:(e:React.ChangeEvent<HTMLInputElement|HTMLSelectElement|HTMLTextAreaElement>)=>setAnswers({...answers,[q.id]:e.target.value})};
        return <label key={q.id}>{q.label}{q.required?' *':''}
        {q.kind==='choice'?<select {...props}><option value="">انتخاب کنید</option>{q.choices?.map(v=><option key={v}>{v}</option>)}</select>:q.kind==='long'?<textarea {...props} maxLength={1000}/>:<input {...props} maxLength={160}/>}</label>
       })}
     </fieldset>:     <details
      className="custom-attach" ref={details} open={attachmentsOpen}
      onToggle={event => {
       const open = event.currentTarget.open;
       setAttachmentsOpen(open);
       if (!open && tape.current) {
        endVoice(tape.current, { kind: 'notice', message: 'بخش پیوست بسته شد؛ ضبط لغو شد و ویس اضافه نشد.' });
       }
      }}
     >
      <summary ref={summary}>عکس، ویدیو یا ویس (اختیاری){files.length>0&&' · '+sizes.format(files.length)}</summary>
      <p id={id + '-limits'} className="custom-attachment-note">تا ۵ فایل، مجموعاً ۵ مگابایت. ویدیو و ویس کوتاه باشند. پیوست‌ها فقط برای تو و همین کسب‌وکار نمایش داده می‌شوند. اگر دوربین باز نشد، از «پیوست فایل» استفاده کن.</p>
      <p id={id + '-quota'} className="custom-attachment-quota" role="status">
       {sizes.format(files.length)} از ۵ فایل{usedBytes > 0 && ' · ' + sizeLabel(usedBytes)}
       {atCapacity && ' · برای افزودن، یکی از پیوست‌ها را حذف کن.'}
      </p>
      <div className="custom-file-options" role="group" aria-label="روش‌های پیوست">
       {picker('پیوست فایل','.jpg,.jpeg,.png,.mp4,.mov,.m4a,.mp3,.ogg,.webm,.wav',<Paperclip size={17} aria-hidden="true"/>)}
       {picker('گرفتن عکس','image/*',<Camera size={17} aria-hidden="true"/>,'environment')}
       {picker('گرفتن ویدیو','video/*',<Video size={17} aria-hidden="true"/>,'environment')}
       <Button ref={micButton} type="button" variant="outline" aria-describedby={mediaDescription}
        onClick={()=>void voice()} disabled={busy || uncertain || recording==='starting' || recording==='finishing' || atCapacity}>
        <Mic size={17} aria-hidden="true"/>
        {recording==='on'?'پایان ضبط':recording==='starting'?'در انتظار دسترسی…':recording==='finishing'?'در حال پایان…':'ضبط ویس'}
       </Button>
       {(recording === 'starting' || recording === 'on') && <Button
        ref={cancelButton} type="button" variant="ghost"
        onClick={() => { if (tape.current) endVoice(tape.current, { kind: 'notice', message: 'ضبط لغو شد و ویس اضافه نشد.' }); }}
       >{recording === 'starting' ? 'لغو درخواست میکروفون' : 'لغو ضبط'}</Button>}
      </div>
      {recording!=='off'&&<p role="status" className="custom-attachment-note">{
       recording==='starting'?'در پنجرهٔ مرورگر می‌توانی اجازه بدهی یا از ضبط صرف‌نظر کنی.'
        :recording==='on'?'در حال ضبط. حداکثر ۶۰ ثانیه.':'در حال آماده‌کردن فایل صوتی…'
      }</p>}
      {attachmentsOpen && mediaMessage}
      {files.length>0&&<ul className="custom-file-list" aria-label="پیوست‌های انتخاب‌شده">{files.map(item=><li key={item.id}>
       <span className="custom-file-meta"><bdi>{item.file.name}</bdi><small>{sizeLabel(item.file.size)}</small></span>
       <button type="button" className="text-action custom-file-remove" aria-label={'حذف '+item.file.name} disabled={editingBlocked}
        onClick={event => removeFile(item,event)}><X size={15} aria-hidden="true"/>حذف</button>
      </li>)}</ul>}
     </details>}
     {(!attachmentsOpen||form) && mediaMessage}
     {busy&&form&&<progress aria-label="در حال ارسال طرح"/>}
     <RequestState error={error} retry={uncertain?()=>void submit():undefined}/>
     <Button type="submit" disabled={editingBlocked||(!!form&&!files.length)||!note.trim()||status==='unknown'||status==='error'||suspended}>{busy?'در حال ارسال…':profile?.name.trim()?'ارسال درخواست':'ادامه و تأیید شماره'}</Button>
    </form>)}
   </section>
  </main>
 </div>;
}
