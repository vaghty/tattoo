"use client";
import {readDraft,writeDraft} from '@/lib/setup/draft';
import { copyJSON } from '@/lib/browser-request';
import { LoadingPanel } from "@/components/ui/loading";
import "@/components/ui/setup-controls.css";
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Link from 'next/link';
import { Check, Clock3, ArrowLeft } from 'lucide-react';
import { ProviderGate, weekdays, type ProviderContext } from './shell';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError } from '@/lib/api/client';
import type { ShopDocument, ShopService, Workspace } from '@/lib/api/contract';

import dynamic from 'next/dynamic';
const SetupConflict=dynamic(()=>import('./setup-conflict'));
const HoursFields = dynamic(() => import('./hours-fields').then(module => module.HoursFields),{loading:()=> <LoadingPanel label="در حال آماده‌کردن برنامهٔ کاری…" size="sm" minHeight={80}/>});
const ServicePortfolioEditor = dynamic(() => import('./service-portfolio-editor').then(module => module.ServicePortfolioEditor), {ssr:false,loading:()=> <LoadingPanel label="در حال خواندن نمونه‌کارها…" size="sm" minHeight={80}/>});
function ServiceEditorLoading({cancel}:{cancel:()=>void}){
 const button=useRef<HTMLButtonElement>(null);
 useLayoutEffect(()=>{button.current?.focus({preventScroll:true})},[]);
 // The single focusable control can cancel the cold chunk while the page is
 // inert. The real editor takes over focus as soon as its module is loaded.
 return createPortal(<><div className="app-dialog-overlay" aria-hidden="true"/><div role="dialog" aria-modal="true" aria-label="آماده‌سازی ویرایش خدمت" className="app-dialog" onKeyDown={event=>{if(event.key==='Tab'){event.preventDefault();button.current?.focus()}else if(event.key==='Escape'){event.preventDefault();event.stopPropagation();cancel()}}}><div className="app-dialog-body"><LoadingPanel label="در حال آماده‌کردن فرم خدمت…" size="sm" minHeight={80}/><Button ref={button} type="button" variant="outline" onClick={cancel}>انصراف</Button></div></div></>,document.body);
}
// Keep the focus-owning loading portal alive until the real lazy portal has
// committed and accepted focus, not merely until its module promise resolves.
const ServiceEditor = dynamic(() => import('./service-fields').then(module => module.ServiceEditor),{loading:()=>null});
const SetupBusinessPhoto = dynamic(() => import('./setup-avatar').then(module => module.SetupBusinessPhoto), {
 ssr: false,
 loading: () => <LoadingPanel label="در حال آماده‌کردن ویرایش عکس…" size="sm" minHeight={64}/>,
});
const UsernameEditor = dynamic(() => import('./username-editor').then(module=>module.UsernameEditor),{loading:()=> <LoadingPanel label="در حال آماده‌کردن آدرس صفحه…" size="sm" minHeight={80}/>});
import { publicProfileURL } from '@/lib/public-site';
const ShareKit = dynamic(() => import('./share-kit').then(m=>m.ShareKit), {ssr:false,loading:()=> <LoadingPanel label="در حال آماده‌کردن ابزار معرفی صفحه…"/>});
import { intervalError, minutesOf, tomanPreview } from '@/lib/setup/fields';
import { useLeaveGuard } from './use-leave-guard';
const ServiceCatalogue = dynamic(() => import('./service-catalogue').then(m => m.ServiceCatalogue), {
 loading: () => <LoadingPanel label="در حال آماده‌کردن خدمات…" size="sm" minHeight={96}/>,
});
import { checkoutReturnFromSetup } from '@/lib/checkout-links';
import './fast-setup.css';

type Section='details'|'services'|'hours'|'publish';
const steps=[{id:'details',title:'آرایشگاه تو'},{id:'services',title:'خدمت و ساعت کاری'},{id:'publish',title:'انتشار صفحه'}]as const;
const sectionTitles: Record<Section, string> = {details:'آرایشگاه تو',services:'خدمت و ساعت کاری',hours:'ساعت کاری',publish:'انتشار صفحه'};
function detailsComplete(document: ShopDocument) {
 return [document.name,document.owner_name,document.address,document.neighborhood].every(value=>value.trim());
}
function defaultWorkweek(): ShopDocument['week'] {
 return weekdays.map(({day})=>({day,intervals:day===5?[]:[{start:'09:00',end:'18:00'}]}));
}
function hasBookableService(document: ShopDocument) {
 return document.services.some(service=>!service.archived&&document.week.some(day=>day.intervals.some(interval=>minutesOf(interval.end)-minutesOf(interval.start)>=service.duration_minutes)));
}
const newService=():ShopService=>({id:'',name:'',price_rial:'',duration_minutes:30,deposit_percent:0,archived:false});
export function SetupScreen({section}:{section?:Section}){return <ProviderGate title={section==='services'?'خدمات و قیمت‌ها':section==='hours'?'ساعت کاری و تعطیلی':'آرایشگاهت را آماده کن'} active={section?`/provider/${section}/`:'/provider/setup/'} ownHeading={section==='services'}>{ctx=><Setup key={ctx.profile.id+':'+ctx.workspace.id} ctx={ctx} initial={section}/>}</ProviderGate>}
function Setup({ctx,initial}:{ctx:ProviderContext;initial?:Section}){
 const {workspace:incoming,api,setWorkspace}=ctx;
 // Hold the original revision for both storage and If-Match until explicit resolution.
 const [workspace,setBase]=useState(incoming);
 const [checkoutReturn,setCheckoutReturn]=useState('');
 useEffect(()=>{if(!initial)setCheckoutReturn(checkoutReturnFromSetup(new URLSearchParams(window.location.search)));},[initial]);
 const initialStep=!detailsComplete({...workspace.document,owner_name:workspace.document.owner_name||ctx.profile.name})?'details':hasBookableService(workspace.document)?'publish':'services';
 const draftKey='setup:'+ctx.profile.id+':'+workspace.id+':'+workspace.version;
 const [step,setStep]=useState<Section>(initial??initialStep);const [draft,setDraft]=useState<ShopDocument>(()=>readDraft(draftKey,{...workspace.document,owner_name:workspace.document.owner_name||ctx.profile.name}));const [published,setPublished]=useState(workspace.published);
 const [error,setError]=useState<Error|null>(null);const [saved,setSaved]=useState('');const [busy,setBusy]=useState(false);const lock=useRef(false);
 const [pending,setPending]=useState<{body:{document:ShopDocument;published:boolean};version:number;key:string}|null>(null);
 const [latest,setLatest]=useState<Workspace|null>(null);const [service,setService]=useState<ShopService|null>(null);const [serviceIndex,setServiceIndex]=useState(-1);
 const [serviceDirty,setServiceDirty]=useState(false);
 const [serviceReady,setServiceReady]=useState(false);
 const serviceOpener=useRef<HTMLElement|null>(null);
 const [portfolioOpen,setPortfolioOpen]=useState(false);
 const [portfolioGuard,setPortfolioGuard]=useState<'ready'|'dirty'|'blocked'>('ready');
 function closeService(){setService(null);setServiceReady(false);setServiceDirty(false);setPortfolioOpen(false);setPortfolioGuard('ready');}

 const [avatarOpenFor, setAvatarOpenFor] = useState('');
 const [avatarSkippedFor, setAvatarSkippedFor] = useState('');
 const [avatarSavedFor, setAvatarSavedFor] = useState('');
 const photoTrigger = useRef<HTMLButtonElement>(null);
 useEffect(()=>{setAvatarOpenFor('')},[step,workspace.id]);
 const [usernameLocked,setUsernameLocked]=useState(false);
 const [customHours,setCustomHours]=useState(false);
 const [editingAddress,setEditingAddress]=useState(false);
 const heading=useRef<HTMLDivElement>(null);
 const lastField=useRef<HTMLElement|null>(null),editor=useRef<HTMLFieldSetElement>(null);
 useEffect(()=>{if(!saved)return;const timer=setTimeout(()=>setSaved(''),4000);return()=>clearTimeout(timer)},[saved]);
 function focusProblem(){requestAnimationFrame(()=>{const empty=Array.from(editor.current?.querySelectorAll<HTMLInputElement|HTMLTextAreaElement>('[data-required="true"]')||[]).find(field=>!field.value.trim());(empty||lastField.current||editor.current?.querySelector<HTMLElement>('input,textarea,button'))?.focus()})}
 useEffect(()=>{if(error)focusProblem()},[error,busy]);
 useEffect(()=>{heading.current?.focus()},[step]);
 // Silently adopt newer revisions only if the previous form was pristine.
 // Otherwise use the existing explicit conflict flow, never a delayed autosave.
 const dirty=JSON.stringify(draft)!==JSON.stringify(workspace.document)||published!==workspace.published;
 useEffect(()=>{
  if(incoming.version<=workspace.version||busy||pending)return;
  if(dirty||service||portfolioGuard!=='ready'||usernameLocked||latest){
   if(!latest||incoming.version>latest.version)setLatest(incoming);
   return;
  }
  setBase(incoming);setDraft(copyJSON(incoming.document));setPublished(incoming.published);
 },[workspace,incoming,dirty,busy,pending,service,portfolioGuard,usernameLocked,latest]);
 async function readConflict(){
  setError(null);
  try{
   const next=await api.call<Workspace>('/v1/provider/workspace',{fresh:true,signal:new AbortController().signal});
   if(next.id===workspace.id&&next.version>workspace.version){
    setLatest(old=>old&&old.version>next.version?old:next);return;
   }
  }catch{/* Leave the draft locked until a newer revision is available. */}
  setLatest(old=>old??workspace);
 }
 // A confirmed username-only update advances the revision without replacing edits.
 function acceptUsername(next:Workspace){
  if(next.id!==workspace.id||next.version<incoming.version)return;
  if(next.published===workspace.published&&JSON.stringify(next.document)===JSON.stringify(workspace.document)){
   writeDraft(draftKey);
   setBase(next);
  }
  setWorkspace(next);
 }
 function clearDraft(){
  writeDraft(draftKey);
  if(service)writeDraft(draftKey+':'+(service.id||'new'));
 }
 const conflict=latest&&!pending?<SetupConflict base={workspace} latest={latest} draft={draft} service={service}
  retry={async()=>{if(lock.current)return;lock.current=true;setBusy(true);try{await readConflict()}finally{lock.current=false;setBusy(false)}}}
  resolve={(doc,index)=>{
   if(lock.current||latest.version<incoming.version)return;
   clearDraft();
   if(index===undefined)closeService();else if(service)setServiceIndex(index);
   setBase(latest);setWorkspace(latest);setDraft(copyJSON(doc));setPublished(latest.published);
   setLatest(null);setError(null);setSaved('');
   if(!service||index===undefined)heading.current?.focus();
  }}/>:null;
 useLeaveGuard(dirty||busy||Boolean(pending)||serviceDirty||portfolioGuard!=='ready'||usernameLocked);
 function change(patch:Partial<ShopDocument>){setDraft(d=>({...d,...patch}));setSaved('');setError(null)}
 const checks=[detailsComplete(draft),draft.services.some(s=>!s.archived),draft.week.some(d=>d.intervals.length),Boolean(workspace.username)];
 const scheduleError=draft.week.map(day=>intervalError(day.intervals)).find(Boolean)||draft.exceptions.map(day=>intervalError(day.intervals)).find(Boolean);
 const serviceFits=hasBookableService(draft);
 function addService(name:string,trigger:HTMLElement) {
  serviceOpener.current=trigger;setServiceReady(false);setServiceIndex(-1);setService({ ...newService(), name });
 }
 function restoreServiceFocus(){
  const trigger=serviceOpener.current;
  if(trigger?.isConnected&&!trigger.matches(':disabled'))trigger.focus({preventScroll:true});
  else heading.current?.focus({preventScroll:true});
 }
 async function save(next?:Section,publish=published,retry=false,document=draft){

  if(!retry&&(pending||latest))return false;
  if(!retry&&!initial&&next&&next!=='details'&&!checks[0]){setError(new Error('نام، محله و آدرس را کامل کن.'));return false}
  if(!retry&&!initial&&next==='publish'&&(!checks[1]||!checks[2]||!serviceFits)){
   setError(new Error(!checks[1]?'یک خدمت فعال اضافه کن.':!checks[2]?'ساعت کاری را انتخاب کن.':'مدت یک خدمت باید در ساعت کاری جا شود.'));
   return false;
  }
  if(!retry&&scheduleError){setError(new Error(scheduleError));focusProblem();return false}
  if(lock.current)return false;
  if(!retry&&JSON.stringify(document)===JSON.stringify(workspace.document)&&publish===workspace.published&&workspace.id){if(next)setStep(next);return workspace}
  const focused=document===draft?globalThis.document.activeElement as HTMLElement:null;
  lock.current=true;setBusy(true);setError(null);setSaved('');
  const attempt=retry&&pending?pending:{body:{document:copyJSON(document),published:publish},version:workspace.version,key:commandKey()};setPending(attempt);
  try{const w=await api.call<Workspace>('/v1/provider/workspace',{method:'POST',body:attempt.body,version:attempt.version,key:attempt.key});clearDraft();setBase(w);setWorkspace(w);setDraft(copyJSON(w.document));setPublished(w.published);setPending(null);setLatest(null);setSaved(w.published?'تغییرات ذخیره شد؛ صفحهٔ آرایشگاه منتشر است.':'پیشرفتت ذخیره شد.');if(next)setStep(next);return w}catch(e){if(e instanceof Error)setError(e.name==='AbortError'?new Error('نتیجهٔ ذخیره روشن نیست؛ همان درخواست را بررسی کن.'):e);if(e instanceof RequestError&&e.status===412){setPending(null);await readConflict()}else if(e instanceof RequestError&&!e.outcomeUnknown&&e.code!=='command.in_flight')setPending(null);return false}finally{lock.current=false;setBusy(false);if(!next)requestAnimationFrame(()=>{if(!error&&focused?.isConnected&&globalThis.document.activeElement===globalThis.document.body)focused.focus()})}
 }
 useEffect(()=>{if(!latest&&!busy)writeDraft(draftKey,dirty?draft:undefined)},[draftKey,draft,dirty,latest,busy]);
 function discardPage(){
  if(lock.current||busy||pending||latest||service||usernameLocked||!window.confirm('تغییرات ذخیره‌نشدهٔ این صفحه حذف شوند؟'))return;
  writeDraft(draftKey);
  setDraft(copyJSON(workspace.document));
  setPublished(workspace.published);
  setError(null);
  setSaved('پیش‌نویس این صفحه حذف شد.');
  heading.current?.focus();
 }
 const current=steps.findIndex(s=>s.id===step);
 const complete=[checks[0],checks[1]&&checks[2]&&serviceFits,published];
 return <div className={initial?'setup-workspace':'setup-workspace fast-setup'}>
  <div inert={!!service} style={{display:'contents'}}>
  {!initial?<ol className="setup-steps fast-setup-steps" aria-label="مراحل آماده‌سازی">{steps.map((s,i)=><li key={s.id}><button type="button" aria-current={step===s.id?'step':undefined} disabled={busy||Boolean(pending)||Boolean(latest)||usernameLocked||!!service||i>current} onClick={()=>setStep(s.id)}><span aria-hidden="true">{complete[i]?<Check size={16}/>:i+1}</span>{s.title}</button></li>)}</ol>:null}
  <div ref={heading} tabIndex={-1} className={initial ? 'sr-only' : 'setup-section-label'}>{!initial?`مرحلهٔ ${(current+1).toLocaleString('fa-IR')} از ۳ · `:''}{sectionTitles[step]}</div>
  <div className={error?"autosave-toast autosave-error":undefined}><RequestState error={error}/></div>
  {!service&&conflict}
  {pending&&!busy?<div className="conflict-panel"><p>نتیجهٔ ذخیره هنوز روشن نیست. بررسی دوباره، همان درخواست را دنبال می‌کند.</p><Button onClick={()=>void save(undefined,published,true)}>بررسی نتیجهٔ ذخیره</Button></div>:null}
  <fieldset ref={editor} onInputCapture={e=>{lastField.current=e.target as HTMLElement}} className="workspace-editor" disabled={busy||Boolean(pending)||Boolean(latest)||!!service}>
   {step==='details'?<section className="editor-sheet"><div className="sheet-heading"><div><h2>مشخصات آرایشگاه</h2><p>این مشخصات در صفحهٔ عمومی دیده می‌شوند.</p></div></div><div className="field-grid"><label>نام و نام خانوادگی آرایشگر (ضروری)<input name="owner_name" data-required="true" value={draft.owner_name} maxLength={100} autoComplete="name" onChange={e=>change({owner_name:e.target.value})}/></label><label>نام آرایشگاه (ضروری)<input name="name" data-required="true" value={draft.name} maxLength={100} placeholder="مثلاً آرایشگاه آراد" onChange={e=>change({name:e.target.value})}/></label><label>شهر و محله (ضروری)<input name="neighborhood" data-required="true" value={draft.neighborhood} maxLength={100} placeholder="مثلاً تهران، یوسف‌آباد" onChange={e=>change({neighborhood:e.target.value})}/></label><label className="span-all">آدرس دقیق (ضروری)<textarea name="address" data-required="true" value={draft.address} rows={3} maxLength={300} placeholder="خیابان، کوچه، پلاک و طبقه" onChange={e=>change({address:e.target.value})}/></label><details className="span-all fast-setup-optional"><summary>افزودن معرفی کوتاه (اختیاری)</summary><label>معرفی کوتاه<textarea value={draft.bio??''} rows={2} maxLength={240} onChange={e=>change({bio:e.target.value})}/></label></details></div><p className="field-note">شمارهٔ تأییدشدهٔ حساب: <bdi dir="ltr">{ctx.profile.phone}</bdi> — شماره در صفحهٔ عمومی نمایش داده نمی‌شود.</p></section>:null}
   {step==='services'&&typeof draft.custom_requests_enabled==='boolean'?<label className="toggle-label">
    <input type="checkbox" checked={draft.custom_requests_enabled} disabled={busy||!!pending||!!latest} onChange={event=>change({custom_requests_enabled:event.target.checked})}/>
    پذیرش درخواست اختصاصی
   </label>:null}
   {step==='services'?<ServiceCatalogue standalone={initial==='services'} services={draft.services} onAdd={addService} onEdit={(item,index,trigger)=>{serviceOpener.current=trigger;setServiceReady(false);setServiceIndex(index);setService({...item});}}/>:null}
   {!initial&&step==='services'?<section className="editor-sheet fast-setup-hours" aria-labelledby="fast-hours-heading">
    <div className="sheet-heading"><Clock3 aria-hidden="true"/><div><h2 id="fast-hours-heading">ساعت رزرو</h2><p>{checks[2]?'برنامهٔ کاری انتخاب شده.':'پیشنهاد: شنبه تا پنجشنبه، ۹ تا ۱۸. جمعه تعطیل.'}</p></div></div>
    {!checks[2]?<Button type="button" variant="outline" onClick={()=>change({week:defaultWorkweek()})}>استفاده از ساعت پیشنهادی</Button>:null}
    <Button type="button" variant="ghost" aria-expanded={customHours} onClick={()=>setCustomHours(value=>!value)}>{customHours?'بستن تنظیمات ساعت':'تنظیم ساعت دلخواه'}</Button>
    {customHours?<HoursFields draft={draft} change={change}/>:null}
   </section>:null}
   {step==='hours'?<section className="editor-sheet"><div className="sheet-heading"><Clock3/><div><h2>چه ساعت‌هایی نوبت می‌دهی؟</h2><p>برنامهٔ معمولت را یک بار بساز؛ هر روز را هر وقت خواستی تغییر بده.</p></div></div>
    <HoursFields draft={draft} change={change}/>
    <p className="field-note">تغییری که نوبت موجود را خارج از ساعت کار قرار دهد ذخیره نمی‌شود. ابتدا آن نوبت را در تقویم بررسی کن.</p>
   </section>:null}
   {!initial && workspace.id && (step==='services' || step==='publish') && avatarSkippedFor!==workspace.id
    ? <section className="editor-sheet fast-setup-avatar" aria-labelledby="setup-avatar-heading">
      <div>
        <h2 id="setup-avatar-heading">عکس کسب‌وکار (اختیاری)</h2>
        <p className="field-note">اگر عکس آماده‌ای نداری، بدون عکس ادامه بده. انتخاب عکس صفحه را منتشر نمی‌کند.</p>
        {avatarSavedFor===workspace.id ? <p role="status">عکس کسب‌وکار ذخیره شد.</p> : null}
      </div>
      <div className="action-row">
        <Button type="button" ref={photoTrigger} variant="outline" aria-haspopup="dialog"
          disabled={avatarOpenFor===workspace.id || usernameLocked} onClick={()=>setAvatarOpenFor(workspace.id)}>انتخاب عکس کسب‌وکار</Button>
        <Button type="button" variant="ghost" onClick={()=>{setAvatarOpenFor('');setAvatarSkippedFor(workspace.id);heading.current?.focus()}}>بعداً</Button>
      </div>
      {avatarOpenFor===workspace.id ? <SetupBusinessPhoto key={workspace.id} api={api} services={workspace.document.services}
        onClose={()=>setAvatarOpenFor('')} onSaved={()=>{setAvatarSavedFor(workspace.id);setAvatarOpenFor('')}}
        restoreFocus={()=>{const trigger=photoTrigger.current;(trigger?.isConnected && !trigger.disabled ? trigger : heading.current)?.focus({preventScroll:true})}}/> : null}
    </section>
    : null}
   {step==='publish'?<><section className="editor-sheet publish-preview"><span className="shop-monogram">{draft.name.slice(0,1)||'و'}</span><h2><bdi>{draft.name||'آرایشگاه تو'}</bdi></h2><p>{draft.neighborhood}</p><p>{draft.address}</p><ul className="completion-list">{['مشخصات آرایشگاه','حداقل یک خدمت','ساعت کاری هفتگی','آدرس اختصاصی صفحه'].map((text,i)=><li key={text}><span className={checks[i]?'complete':'incomplete'}>{checks[i]?<Check size={18}/>:i+1}</span>{text}{i===0||i===1?<button className="text-action" type="button" onClick={()=>setStep(i===0?'details':'services')}>ویرایش<span className="sr-only"> {text}</span></button>:null}</li>)}</ul><details className="setup-review fast-setup-optional"><summary>مرور خدمات و برنامهٔ هفتگی</summary><h3>خدمات آمادهٔ رزرو</h3>{draft.services.filter(s=>!s.archived).map((s,i)=><p key={s.id||i}>{s.name} · {s.duration_minutes.toLocaleString('fa-IR')} دقیقه · {tomanPreview(s.price_rial)?.number??'قیمت با هماهنگی'}</p>)}<h3>برنامهٔ هفتگی</h3>{weekdays.map(({day,name})=><p key={day}>{name}: {draft.week.find(d=>d.day===day)?.intervals.map(i=>i.start+' تا '+i.end).join('، ')||'تعطیل'}</p>)}</details>{workspace.username?<p className="fast-setup-preview-url" dir="ltr">{publicProfileURL(workspace.username,workspace.public_url,workspace.public_subdomain)}</p>:null}{!serviceFits?<p className="field-error">مدت حداقل یک خدمت باید در یک بازهٔ کاری جا شود.</p>:null}<p className="field-note">انتشار فقط با انتخاب خودت انجام می‌شود. اطلاعات مالی لازم نیست.</p><Button disabled={usernameLocked||(published?false:!checks.every(Boolean)||!serviceFits)} onClick={()=>void save(undefined,!published)}>{published?'توقف انتشار صفحه':'انتشار صفحهٔ آرایشگاه'}</Button>{workspace.published&&!dirty?<a className="text-action" href={publicProfileURL(workspace.username, workspace.public_url, workspace.public_subdomain)}>دیدن صفحهٔ عمومی <ArrowLeft size={16}/></a>:null}</section>
   {!initial&&workspace.id?<section className="fast-setup-address"><Button type="button" variant="outline" disabled={editingAddress&&usernameLocked} aria-expanded={editingAddress} onClick={()=>setEditingAddress(value=>!value)}>{editingAddress?'بستن ویرایش آدرس':'تغییر آدرس صفحه (اختیاری)'}</Button>{editingAddress?<UsernameEditor ctx={{...ctx,workspace,setWorkspace:acceptUsername}} onBlockedChange={setUsernameLocked}/>:null}</section>:null}
   </>:null}
  </fieldset>
  {!initial&&step==='publish'&&workspace.published&&!dirty?<ShareKit key={workspace.username} username={workspace.username} name={workspace.document.name} address={workspace.document.address} publicURL={workspace.public_url} publicSubdomain={workspace.public_subdomain}/>:null}
  {dirty&&!busy&&!pending&&!latest&&!service&&!usernameLocked?
   <Button type="button" variant="outline" onClick={discardPage}>حذف پیش‌نویس این صفحه</Button>:null}
  {saved&&!service?<p role="status" className="autosave-toast"><Check size={18}/>{saved}</p>:null}
  {!initial&&checkoutReturn&&workspace.id&&!dirty&&!busy&&!pending&&!latest&&!service?<div className="action-row"><Button asChild><Link href={checkoutReturn}>ادامهٔ خرید پرو <ArrowLeft size={16} aria-hidden="true"/></Link></Button></div>:null}
  {!latest&&(initial!=='services'||busy||dirty||pending||error)?<div className="save-bar"><span>{busy?'در حال ذخیره…':(dirty||usernameLocked)?'تغییرات هنوز ذخیره نشده‌اند':'همهٔ تغییرات ذخیره شده‌اند'}</span><div className="action-row">{initial&&dirty?<Button disabled={busy||!!pending||!!latest||usernameLocked||!!service} onClick={()=>void save()}>ذخیره تغییرات</Button>:null}{!initial&&current>0?<Button variant="ghost" disabled={busy||Boolean(pending)||Boolean(latest)||usernameLocked||!!service} onClick={()=>setStep(steps[current-1].id)}>مرحلهٔ قبل</Button>:null}{!initial&&current<steps.length-1?<Button disabled={busy||Boolean(pending)||Boolean(latest)||usernameLocked||!!service} onClick={()=>void save(steps[current+1].id)}>ادامه<ArrowLeft size={16}/></Button>:<Button asChild variant="outline"><Link href="/provider/">رفتن به دفتر نوبت</Link></Button>}</div></div>:null}
  </div>
  {service&&!serviceReady?<ServiceEditorLoading cancel={()=>{closeService();requestAnimationFrame(restoreServiceFocus)}}/>:null}
  {service?<ServiceEditor setReady={setServiceReady} draftKey={draftKey+":"+(service.id||"new")} onDirtyChange={setServiceDirty} initial={service} editing={serviceIndex>=0} busy={busy||Boolean(pending)||Boolean(latest)}
   onClose={()=>{if(lock.current||busy||pending||latest||portfolioGuard==='blocked')return;if(!(serviceDirty||portfolioGuard==='dirty')||window.confirm('تغییرات خدمت ذخیره نشده است. پنجره بسته شود؟')){writeDraft(draftKey+":"+(service.id||"new"));closeService()}}}
   restoreFocus={restoreServiceFocus}
   beforeFields={<>{error?<div className="autosave-toast autosave-error"><RequestState error={error}/></div>:null}{saved?<p role="status" className="autosave-toast">{saved}</p>:null}{pending&&!busy?<Button onClick={async()=>{if(await save(undefined,published,true)&&portfolioGuard==='ready')closeService()}}>بررسی نتیجهٔ ذخیره</Button>:null}{conflict}</>}
   onSave={async(value,close)=>{const services=[...draft.services];if(serviceIndex<0)services.push(value);else services[serviceIndex]=value;const document={...draft,services};const result=await save(undefined,published,false,document);if(result){setServiceDirty(false);if(close&&portfolioGuard==='ready')closeService();else{const index=serviceIndex<0?services.length-1:serviceIndex;setServiceIndex(index);setService(result.document.services[index])}}return Boolean(result)}}>
  {service.id&&!service.archived && <div className="service-portfolio-entry">
   {!portfolioOpen ? <Button type="button" variant="outline" disabled={busy||Boolean(pending)||Boolean(latest)} onClick={()=>setPortfolioOpen(true)}>نمونه‌کارهای این خدمت</Button>
   :<ServicePortfolioEditor key={service.id} api={api} service={service} onGuardChange={setPortfolioGuard}/>}
  </div>}
  </ServiceEditor>:null}
 </div>;
}
