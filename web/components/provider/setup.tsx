"use client";
import { copyJSON } from '@/lib/browser-request';
import { LoadingPanel } from "@/components/ui/loading";
import "@/components/ui/setup-controls.css";
import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { Check, Pencil, Plus, Scissors, Clock3, Store, ArrowLeft, AtSign } from 'lucide-react';
import { ProviderGate, weekdays, money, type ProviderContext } from './shell';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { RequestState } from '@/components/ui/request-state';
import { commandKey, RequestError } from '@/lib/api/client';
import type { ShopDocument, ShopService, Workspace } from '@/lib/api/contract';

import dynamic from 'next/dynamic';
const HoursFields = dynamic(() => import('./hours-fields').then(module => module.HoursFields),{loading:()=> <LoadingPanel label="در حال آماده‌کردن برنامهٔ کاری…" size="sm" minHeight={80}/>});
const ServiceFields = dynamic(() => import('./service-fields').then(module => module.ServiceFields),{loading:()=> <LoadingPanel label="در حال آماده‌کردن فرم خدمت…" size="sm" minHeight={80}/>});
const UsernameEditor = dynamic(() => import('./username-editor').then(module=>module.UsernameEditor),{loading:()=> <LoadingPanel label="در حال آماده‌کردن آدرس صفحه…" size="sm" minHeight={80}/>});
import { publicProfileURL } from '@/lib/public-site';
const ShareKit = dynamic(() => import('./share-kit').then(m=>m.ShareKit), {ssr:false,loading:()=> <LoadingPanel label="در حال آماده‌کردن ابزار معرفی صفحه…"/>});
import { intervalError, minutesOf, tomanPreview } from '@/lib/setup/fields';
import { useLeaveGuard } from './use-leave-guard';
import { checkoutReturnFromSetup } from '@/lib/subscription';

type Section='details'|'services'|'hours'|'username'|'publish';
const steps=[{id:'details',title:'آرایشگاه تو',icon:Store},{id:'services',title:'خدمات و قیمت',icon:Scissors},{id:'hours',title:'ساعت کاری',icon:Clock3},{id:'username',title:'آدرس صفحه',icon:AtSign},{id:'publish',title:'مرور و انتشار',icon:Check}]as const;
const newService=():ShopService=>({id:'',name:'',price_rial:'',duration_minutes:30,deposit_percent:0,archived:false});
export function SetupScreen({section}:{section?:Section}){return <ProviderGate title={section==='services'?'خدمات و قیمت‌ها':section==='hours'?'ساعت کاری و تعطیلی':'آرایشگاهت را آماده کن'} active={section?`/provider/${section}/`:'/provider/setup/'}>{ctx=><Setup ctx={ctx} initial={section}/>}</ProviderGate>}
function Setup({ctx,initial}:{ctx:ProviderContext;initial?:Section}){
 const {workspace,api,setWorkspace}=ctx;
 const [checkoutReturn,setCheckoutReturn]=useState('');
 useEffect(()=>{if(!initial)setCheckoutReturn(checkoutReturnFromSetup(new URLSearchParams(window.location.search)));},[initial]);
 const initialStep=workspace.document.name?(workspace.document.services.some(s=>!s.archived)?(workspace.document.week.some(d=>d.intervals.length)?(workspace.published?'publish':'username'):'hours'):'services'):'details';
 const [step,setStep]=useState<Section>(initial??initialStep);const [draft,setDraft]=useState<ShopDocument>(()=>({...copyJSON(workspace.document),owner_name:workspace.document.owner_name||ctx.profile.name}));const [published,setPublished]=useState(workspace.published);
 const [error,setError]=useState<Error|null>(null);const [saved,setSaved]=useState('');const [busy,setBusy]=useState(false);const lock=useRef(false);
 const [pending,setPending]=useState<{body:{document:ShopDocument;published:boolean};version:number;key:string}|null>(null);
 const [latest,setLatest]=useState<Workspace|null>(null);const [service,setService]=useState<ShopService|null>(null);const [serviceIndex,setServiceIndex]=useState(-1);
 const [serviceDirty,setServiceDirty]=useState(false);
 const [usernameLocked,setUsernameLocked]=useState(false);
 const heading=useRef<HTMLDivElement>(null);
 const editor=useRef<HTMLFieldSetElement>(null), blurTimer=useRef<ReturnType<typeof setTimeout>|null>(null);
 const lastField=useRef<HTMLElement|null>(null);
 const autoSave=useRef(()=>{});
 autoSave.current=()=>{if(!globalThis.document.hidden&&dirty&&!lock.current&&!pending&&!latest)void save()};
 useEffect(()=>()=>{if(blurTimer.current)clearTimeout(blurTimer.current)},[]);
 useEffect(()=>{if(!saved)return;const timer=setTimeout(()=>setSaved(''),4000);return()=>clearTimeout(timer)},[saved]);
 function focusProblem(){requestAnimationFrame(()=>{const empty=Array.from(editor.current?.querySelectorAll<HTMLInputElement|HTMLTextAreaElement>('[data-required="true"]')||[]).find(field=>!field.value.trim());((error instanceof RequestError?lastField.current:null)||empty||lastField.current||editor.current?.querySelector<HTMLElement>('input,textarea,button'))?.focus()})}
 useEffect(()=>{if(error)focusProblem()},[error,busy]);
 useEffect(()=>{heading.current?.focus()},[step]);
 const dirty=JSON.stringify(draft)!==JSON.stringify(workspace.document)||published!==workspace.published;
 useLeaveGuard(dirty||busy||Boolean(pending)||serviceDirty||usernameLocked);
 function change(patch:Partial<ShopDocument>){setDraft(d=>({...d,...patch}));setSaved('');setError(null)}
 const checks=[Boolean(draft.name.trim()&&draft.owner_name.trim()&&draft.address.trim()&&draft.neighborhood.trim()),draft.services.some(s=>!s.archived),draft.week.some(d=>d.intervals.length),Boolean(workspace.username)];
 const scheduleError=draft.week.map(day=>intervalError(day.intervals)).find(Boolean)||draft.exceptions.map(day=>intervalError(day.intervals)).find(Boolean);
 const serviceFits=draft.services.some(service=>!service.archived&&draft.week.some(day=>day.intervals.some(interval=>minutesOf(interval.end)-minutesOf(interval.start)>=service.duration_minutes)));
 const activeServiceCount = draft.services.filter(service => !service.archived).length;
 function addService(name = '') {
  setServiceIndex(-1);
  setService({ ...newService(), name });
 }
 async function save(next?:Section,publish=published,retry=false,document=draft){
  if(blurTimer.current)clearTimeout(blurTimer.current);
  if(!retry&&(pending||latest))return false;
  if(!retry&&next&&steps.findIndex(item=>item.id===next)>steps.findIndex(item=>item.id===step)&&step==='details'&&!checks[0]){setError(new Error('نام خودت، نام آرایشگاه، محله و آدرس را برای ادامه کامل کن.'));return}
  if(!retry&&next&&steps.findIndex(item=>item.id===next)>steps.findIndex(item=>item.id===step)&&step==='services'&&!checks[1]){setError(new Error('برای ادامه، حداقل یک خدمت فعال اضافه کن.'));return}
  if(!retry&&next&&steps.findIndex(item=>item.id===next)>steps.findIndex(item=>item.id===step)&&step==='hours'&&!checks[2]){setError(new Error('برای ادامه، حداقل یک روز کاری انتخاب کن و برنامه را اعمال کن.'));return}
  if(!retry&&scheduleError){setError(new Error(scheduleError));focusProblem();return false}
  if(lock.current)return false;
  if(!retry&&JSON.stringify(document)===JSON.stringify(workspace.document)&&publish===workspace.published&&workspace.id){if(next)setStep(next);return workspace}
  const focused=document===draft?globalThis.document.activeElement as HTMLElement:null;
  lock.current=true;setBusy(true);setError(null);setSaved('');
  const attempt=retry&&pending?pending:{body:{document:copyJSON(document),published:publish},version:workspace.version,key:commandKey()};setPending(attempt);
  try{const w=await api.call<Workspace>('/v1/provider/workspace',{method:'POST',body:attempt.body,version:attempt.version,key:attempt.key});setWorkspace(w);setDraft(copyJSON(w.document));setPublished(w.published);setPending(null);setLatest(null);setSaved(w.published?'تغییرات ذخیره شد؛ صفحهٔ آرایشگاه منتشر است.':'پیشرفتت ذخیره شد.');if(next)setStep(next);return w}catch(e){if(e instanceof Error)setError(e.name==='AbortError'?new Error('نتیجهٔ ذخیره روشن نیست؛ همان درخواست را بررسی کن.'):e);if(e instanceof RequestError&&e.status===412){setPending(null);try{setLatest(await api.call<Workspace>('/v1/provider/workspace',{fresh:true}))}catch{}}else if(e instanceof RequestError&&!e.outcomeUnknown&&e.code!=='command.in_flight')setPending(null);return false}finally{lock.current=false;setBusy(false);if(!next)requestAnimationFrame(()=>{if(!error&&focused?.isConnected&&globalThis.document.activeElement===globalThis.document.body)focused.focus()})}
 }
 useEffect(()=>{if(step!=='hours'||!dirty||busy||pending||latest||error)return;const timer=setTimeout(()=>void save(),500);return()=>clearTimeout(timer)});
 const current=steps.findIndex(s=>s.id===step);
 return <div className="setup-workspace">
  {!initial?<><p className="page-intro">قدم‌به‌قدم دفتر نوبتت را آماده کنیم. فقط اطلاعات ضروری را می‌گیریم؛ تغییرات با خروج از فیلد خودکار ذخیره می‌شوند.</p><ol className="setup-steps">{steps.map((s,i)=><li key={s.id}><button type="button" aria-current={step===s.id?'step':undefined} disabled={busy||Boolean(pending)||Boolean(latest)||usernameLocked} onClick={()=>void save(s.id)}><span>{i<4&&checks[i]?<Check size={16}/>:i+1}</span>{s.title}</button></li>)}</ol></>:null}
  <div ref={heading} tabIndex={-1} className={initial ? 'sr-only' : 'setup-section-label'}>{!initial?`مرحلهٔ ${(current+1).toLocaleString('fa-IR')} از ۵ · `:''}{steps[current].title}</div>
  <div className={error?"autosave-toast autosave-error":undefined}><RequestState error={error}/></div>
  {latest?<div className="conflict-panel"><h2>پیش‌نویس تو نگه داشته شده</h2><p>نسخهٔ ذخیره‌شده در صفحهٔ دیگر را پیش از جایگزین کردن مقایسه کن.</p><details><summary>نمایش نسخهٔ تازه</summary><pre>{JSON.stringify(latest.document,null,2)}</pre></details><div className="action-row"><Button variant="outline" onClick={()=>{setDraft(copyJSON(latest.document));setPublished(latest.published);setWorkspace(latest);setLatest(null);setError(null)}}>استفاده از نسخهٔ تازه</Button><Button onClick={()=>{setWorkspace(latest);setLatest(null);setError(null)}}>نگه داشتن پیش‌نویس برای ذخیره</Button></div></div>:null}
  {pending&&!busy?<div className="conflict-panel"><p>نتیجهٔ ذخیره هنوز روشن نیست. بررسی دوباره، همان درخواست را دنبال می‌کند.</p><Button onClick={()=>void save(undefined,published,true)}>بررسی نتیجهٔ ذخیره</Button></div>:null}
  <fieldset ref={editor} onBlurCapture={event=>{
   // Hiding the workspace can blur the field. Keep that draft local.
   if(step!=='details'||globalThis.document.hidden)return;
   lastField.current=event.target as HTMLElement;
   if(blurTimer.current)clearTimeout(blurTimer.current);
   blurTimer.current=setTimeout(()=>autoSave.current(),150);
  }} className="workspace-editor" disabled={busy||Boolean(pending)||Boolean(latest)}>
   {step==='details'?<section className="editor-sheet"><div className="sheet-heading"><Store/><div><h2>از اسم آرایشگاه شروع کنیم</h2><p>این مشخصات در صفحهٔ عمومی تو دیده می‌شوند.</p></div></div><div className="field-grid"><label>نام و نام خانوادگی آرایشگر (ضروری)<input name="owner_name" data-required="true" value={draft.owner_name} maxLength={100} autoComplete="name" onChange={e=>change({owner_name:e.target.value})}/></label><label>نام آرایشگاه (ضروری)<input name="name" data-required="true" value={draft.name} maxLength={100} placeholder="مثلاً آرایشگاه آراد" onChange={e=>change({name:e.target.value})}/></label><label>شهر و محله (ضروری)<input name="neighborhood" data-required="true" value={draft.neighborhood} maxLength={100} placeholder="مثلاً تهران، یوسف‌آباد" onChange={e=>change({neighborhood:e.target.value})}/></label><label className="span-all">معرفی کوتاه (اختیاری)<textarea value={draft.bio??''} rows={3} maxLength={240} placeholder="سبک کار و تخصصت را کوتاه معرفی کن" onChange={e=>change({bio:e.target.value})}/></label><label className="span-all">آدرس دقیق (ضروری)<textarea name="address" data-required="true" value={draft.address} rows={3} maxLength={300} placeholder="خیابان، کوچه، پلاک و طبقه" onChange={e=>change({address:e.target.value})}/></label></div><p className="field-note">شمارهٔ تأییدشدهٔ حساب: <bdi dir="ltr">{ctx.profile.phone}</bdi> — شماره در صفحهٔ عمومی نمایش داده نمی‌شود.</p></section>:null}
   {step==='services'?<section className="editor-sheet service-editor">
    <div className="service-editor-heading">
     <div className="sheet-heading"><Scissors aria-hidden="true"/><div><h2>هر خدمت، قیمت و زمان روشن</h2><p>{activeServiceCount.toLocaleString('fa-IR')} خدمت فعال{draft.services.length > activeServiceCount ? ` · ${(draft.services.length - activeServiceCount).toLocaleString('fa-IR')} بایگانی‌شده` : ''}</p></div></div>
     <Button onClick={() => addService()} disabled={draft.services.length >= 50}><Plus aria-hidden="true"/>افزودن خدمت</Button>
    </div>
    {!draft.services.length?<div className="empty-workspace"><Scissors size={30} aria-hidden="true"/><h3>اولین خدمتت را اضافه کن</h3><p>از یک عنوان آماده شروع کن. قیمت و مدت را خودت تعیین می‌کنی.</p><div className="action-row">{['کوتاهی مو','اصلاح ریش','کوتاهی مو و ریش'].map(name=><Button key={name} variant="outline" onClick={() => addService(name)}>{name}</Button>)}</div></div>:null}
    {draft.services.length ? <div className="service-editor-list">{draft.services.map((item, index) =>
     <article key={item.id || index} className={item.archived ? 'archived' : undefined}>
      <div className="service-editor-card-title"><h3>{item.name}</h3>{item.archived ? <span className="quiet-badge">بایگانی</span> : null}</div>
      <strong>{money(item.price_rial)}</strong>
      <span className="service-editor-meta"><Clock3 size={15} aria-hidden="true"/>{item.duration_minutes.toLocaleString('fa-IR')} دقیقه · {item.deposit_percent ? `بیعانه ${item.deposit_percent.toLocaleString('fa-IR')}٪` : 'بدون بیعانه'}</span>
      <Button size="sm" variant="outline" onClick={() => { setServiceIndex(index); setService({ ...item }); }}><Pencil aria-hidden="true"/>ویرایش<span className="sr-only"> {item.name}</span></Button>
     </article>
    )}</div> : null}
    <p className="field-note">بیعانه در جزئیات رزرو آنلاین نمایش داده می‌شود.</p>
   </section>:null}
   {step==='hours'?<section className="editor-sheet"><div className="sheet-heading"><Clock3/><div><h2>چه وقت‌هایی روی صندلی هستی؟</h2><p>برنامهٔ معمولت را یک بار بساز؛ هر روز را هر وقت خواستی تغییر بده.</p></div></div>
    <HoursFields draft={draft} change={change}/>
    <p className="field-note">تغییری که نوبت موجود را خارج از ساعت کار قرار دهد ذخیره نمی‌شود. ابتدا آن نوبت را در تقویم بررسی کن.</p>
   </section>:null}
   {step==='username'?<UsernameEditor ctx={ctx} onBlockedChange={setUsernameLocked}/>:null}
   {step==='publish'?<section className="editor-sheet publish-preview"><span className="shop-monogram">{draft.name.slice(0,1)||'و'}</span><h2>{draft.name||'آرایشگاه تو'}</h2><p>{draft.neighborhood}</p><p>{draft.address}</p><ul className="completion-list">{['مشخصات آرایشگاه','حداقل یک خدمت','ساعت کاری هفتگی','آدرس اختصاصی صفحه'].map((text,i)=><li key={text}><span className={checks[i]?'complete':'incomplete'}>{checks[i]?<Check size={18}/>:i+1}</span>{text}<button className="text-action" onClick={()=>{if(steps[i].id==='username'&&(dirty||!workspace.id)){void save('username');return}setStep(steps[i].id)}}>ویرایش</button></li>)}</ul><div className="setup-review"><h3>خدمات آمادهٔ رزرو</h3>{draft.services.filter(s=>!s.archived).map((s,i)=><p key={s.id||i}>{s.name} · {s.duration_minutes.toLocaleString('fa-IR')} دقیقه · {tomanPreview(s.price_rial)?.number}</p>)}<h3>برنامهٔ هفتگی</h3>{weekdays.map(({day,name})=><p key={day}>{name}: {draft.week.find(d=>d.day===day)?.intervals.map(i=>i.start+' تا '+i.end).join('، ')||'تعطیل'}</p>)}{workspace.username?<p dir="ltr">/business/@{workspace.username}</p>:null}</div>{!serviceFits?<p className="field-error">مدت حداقل یک خدمت باید در یک بازهٔ کاری جا شود.</p>:null}<p className="field-note">برای انتشار، دست‌کم یک خدمت باید کامل در ساعت کاری جا شود. اطلاعات مالی و شبا در این مرحله لازم نیست.</p><Button disabled={published?false:!checks.every(Boolean)||!serviceFits} onClick={()=>void save(undefined,!published)}>{published?'توقف انتشار صفحه':'انتشار صفحهٔ آرایشگاه'}</Button>{workspace.published&&!dirty?<a className="text-action" href={publicProfileURL(workspace.username, workspace.public_url)}>دیدن صفحهٔ عمومی <ArrowLeft size={16}/></a>:null}</section>:null}
  </fieldset>
  {!initial&&step==='publish'&&workspace.published&&!dirty?<ShareKit key={workspace.username} username={workspace.username} name={workspace.document.name} publicURL={workspace.public_url}/>:null}
  {saved&&!service?<p role="status" className="autosave-toast"><Check size={18}/>{saved}</p>:null}
  {!initial&&checkoutReturn&&workspace.id&&!dirty&&!busy&&!pending&&!latest&&!service?<div className="action-row"><Button asChild><Link href={checkoutReturn}>ادامهٔ خرید پرو <ArrowLeft size={16} aria-hidden="true"/></Link></Button></div>:null}
  <div className="save-bar"><span>{busy?'در حال ذخیره…':(dirty||usernameLocked)?'تغییرات هنوز ذخیره نشده‌اند':'همهٔ تغییرات ذخیره شده‌اند'}</span><div className="action-row">{!initial&&current>0?<Button variant="ghost" disabled={busy||Boolean(pending)||Boolean(latest)||usernameLocked} onClick={()=>void save(steps[current-1].id)}>مرحلهٔ قبل</Button>:null}{!initial&&current<4?<Button disabled={busy||Boolean(pending)||Boolean(latest)||usernameLocked} onClick={()=>void save(steps[current+1].id)}>ادامه<ArrowLeft size={16}/></Button>:<Button asChild variant="outline"><Link href="/provider/">رفتن به دفتر نوبت</Link></Button>}</div></div>
  <Dialog open={Boolean(service)} onOpenChange={open=>{if(busy||pending||latest)return;if(!open&&(!serviceDirty||window.confirm('تغییرات خدمت ذخیره نشده است. پنجره بسته شود؟'))){setService(null);setServiceDirty(false)}}}><DialogContent className="workspace-dialog"><DialogTitle className="dialog-title">{serviceIndex<0?'خدمت تازه':'ویرایش خدمت'}</DialogTitle><DialogDescription>قیمت و زمان را روشن کن؛ مشتری با خیال راحت انتخاب می‌کند.</DialogDescription>{error?<div className="autosave-toast autosave-error"><RequestState error={error}/></div>:null}{saved?<p role="status" className="autosave-toast">{saved}</p>:null}{pending&&!busy?<Button onClick={async()=>{if(await save(undefined,published,true)){setService(null);setServiceDirty(false)}}}>بررسی نتیجهٔ ذخیره</Button>:null}{latest?<div className="conflict-panel"><p>نسخهٔ تازه‌ای ثبت شده؛ پیش‌نویس خدمت نگه داشته شده است.</p><Button onClick={()=>{setWorkspace(latest);setDraft(copyJSON(latest.document));setLatest(null);setError(null)}}>ادامه با نسخهٔ تازه و پیش‌نویس خدمت</Button></div>:null}{service?<ServiceFields onDirtyChange={setServiceDirty} initial={service} editing={serviceIndex>=0} busy={busy||Boolean(pending)||Boolean(latest)} onSave={async (value,close)=>{const services=[...draft.services];if(serviceIndex<0)services.push(value);else services[serviceIndex]=value;const document={...draft,services};const result=await save(undefined,published,false,document);if(result){setServiceDirty(false);if(close)setService(null);else{const index=serviceIndex<0?services.length-1:serviceIndex;setServiceIndex(index);setService(result.document.services[index])}}return Boolean(result)}}/>:null}</DialogContent></Dialog>
 </div>;
}
