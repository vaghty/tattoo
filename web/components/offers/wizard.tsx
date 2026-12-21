'use client';
import { contactQuery } from '@/lib/contact-query';
import { digits } from '@/lib/setup/fields';
import { copyJSON } from '@/lib/browser-request';
import { useEffect, useRef, useState } from 'react';
import { Gift, ChevronLeft, ChevronRight } from 'lucide-react';
import type { Offer, OfferDefinition, OfferRule, OfferTemplate, OfferAudiencePage, OfferSegment } from '@/lib/api/contract';
import type { ProviderContext } from '@/components/provider/shell';
import { useCommand } from '@/components/provider/use-command';
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { AmountInput } from '@/components/ui/amount-input';
import { DatePicker } from '@/components/ui/date-picker';
import { TimePicker } from '@/components/ui/time-picker';
import { RequestState } from '@/components/ui/request-state';
import { money, dateKey, today, weekdays } from '@/lib/format';
import { discountLabel } from './shared';
import { TemplateIcon } from './template-icon';

const steps=['انتخاب نوع پیشنهاد','تخفیف و خدمات','مخاطب‌ها','زمان‌بندی','نمایش و خبررسانی','پیش‌نمایش و انتشار'];
const categories:Record<string,string>={all:'همه',personal:'اختصاصی',acquisition:'مشتری جدید',loyalty:'وفاداری',reactivation:'بازگشت',scheduling:'زمان‌های خلوت',seasonal:'مناسبت‌ها',creative:'ایده‌های بیشتر'};
const ruleNames:Partial<Record<OfferRule['type'],string>>={COMPLETED_VISIT_COUNT:'تعداد مراجعهٔ انجام‌شده',VISITS_WITHIN_PERIOD:'مراجعه در ماه شمسی',DAYS_SINCE_LAST_VISIT:'روزهای گذشته از آخرین مراجعه',ADVANCE_BOOKING_DAYS:'حداقل روز تا زمان نوبت',LAST_MINUTE_HOURS:'حداکثر ساعت تا زمان نوبت',ASSOCIATED_WITHIN_DAYS:'روزهای فرصت پس از آشنایی',MAX_CAPACITY_PERCENT:'حداکثر درصد ظرفیت پُر',TOTAL_HISTORICAL_SPEND:'حداقل دریافتی واقعی گذشته',MINIMUM_SPEND:'حداقل مبلغ این رزرو',BIRTHDAY_WINDOW:'بازهٔ تولد',ANNIVERSARY_WINDOW:'بازهٔ سالگرد',BUNDLE_SERVICES:'خدماتی که باید با هم رزرو شوند',SERVICE_INCLUDED:'حداقل یکی از این خدمات',CUSTOMER_IN_SEGMENT:'عضویت در گروه مشتریان'};
const dayOf=(iso:string|null)=>iso?dateKey(new Date(iso)):'';
const timeOf=(iso:string|null)=>iso?new Date(iso).toLocaleTimeString('en-GB',{timeZone:'Asia/Tehran',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}):'09:00';
const timestamp=(date:string,time:string)=>date?new Date(date+'T'+time+':00+03:30').toISOString():null;
const toggle=(ids:string[],id:string)=>ids.includes(id)?ids.filter(x=>x!==id):[...ids,id];
function initialDefinition(templates:OfferTemplate[],offer:Offer|null,client:string,slotStart:string,slotEnd:string){
 const template=templates.find(t=>t.id===(slotStart?'empty_slot':client?'personal':'first_visit'))??templates[0];
 const d=copyJSON(offer?.definition??template.definition);
 if(!offer&&slotStart&&slotEnd&&!Number.isNaN(Date.parse(slotStart))&&!Number.isNaN(Date.parse(slotEnd))){d.schedule.appointment_from=slotStart;d.schedule.appointment_until=slotEnd;d.schedule.expires_at=slotEnd;d.visibility.style='clock'}
 return d;
}
function offerDate(value:string|null, fallback:string) {
 if(!value)return fallback;
 if(!Number.isFinite(Date.parse(value)))return 'تاریخ نامعتبر';
 return new Date(value).toLocaleString('fa-IR',{timeZone:'Asia/Tehran',dateStyle:'medium',timeStyle:'short'});
}

export function OfferWizard({ctx,templates,offer,initialClient='',slotStart='',slotEnd='',onClose,onSaved}:{ctx:ProviderContext;templates:OfferTemplate[];offer:Offer|null;initialClient?:string;slotStart?:string;slotEnd?:string;onClose:()=>void;onSaved:()=>void}){
 const [definition,setDefinition]=useState(()=>initialDefinition(templates,offer,initialClient,slotStart,slotEnd)),[step,setStep]=useState(offer||initialClient||slotStart?1:0),[category,setCategory]=useState('all'),[search,setSearch]=useState(''),[recipients,setRecipients]=useState<string[]>(initialClient?[initialClient]:[]),[segments,setSegments]=useState<OfferSegment[]>([]),[segmentName,setSegmentName]=useState(''),[error,setError]=useState<Error|null>(null),[savedDraft,setSavedDraft]=useState(false);
 const [checking,setChecking]=useState(false);
 const preflight=useRef<AbortController|null>(null);
 useEffect(()=>{
  // React Activity can hide and later restore this same editor instance.
  setChecking(false);
  return ()=>{preflight.current?.abort();preflight.current=null};
 },[]);
 const cmd=useCommand(ctx.api),initial=useRef(JSON.stringify(definition)),d=definition,services=ctx.workspace.document.services.filter(s=>!s.archived),blocked=checking||cmd.busy||cmd.unknown,dirty=initial.current!==JSON.stringify(d)||recipients.length>0;
 useLeaveGuard(dirty);useEffect(()=>{let live=true;void ctx.api.call<OfferSegment[]>('/v1/provider/offer-segments').then(v=>{if(live)setSegments(v)}).catch(e=>{if(live&&e instanceof Error&&e.name!=='AbortError')setError(e)});return()=>{live=false}},[ctx.api]);
 function patch(next:Partial<OfferDefinition>){setDefinition(old=>({...old,...next}));setSavedDraft(false)}
 function close(){if(!blocked&&(!dirty||window.confirm('تغییرات پیشنهاد ذخیره نشده است. خارج می‌شوی؟')))onClose()}
 function selectTemplate(template:OfferTemplate){const next=copyJSON(template.definition);next.status='draft';setDefinition(next);setRecipients([]);setStep(1);setError(null)}
 function changeAudience(a:OfferDefinition['audience']){patch({audience:a,category:a==='assigned'?'personal':d.category==='personal'?'promotion':d.category,visibility:{...d.visibility,public:a==='assigned'?false:d.visibility.public,profile:a==='assigned'?false:d.visibility.profile,badge:a==='assigned'?false:d.visibility.badge}})}
 async function save(publish:boolean){
  if(blocked||preflight.current)return;
  setError(null);
  if(publish||offer?.definition.status==='active'){
   const {starts_at,expires_at}=d.schedule;
   const start=starts_at?Date.parse(starts_at):Date.now();
   if(!Number.isFinite(start)||(expires_at&&!(Date.parse(expires_at)>Math.max(start,Date.now())))){
    setStep(3);
    setError(new Error('پایان پیشنهاد باید بعد از شروع و زمان فعلی باشد.'));
    return;
   }
   if(d.audience==='segment'&&d.segment_ids.length){
    const controller=new AbortController();
    preflight.current=controller;
    setChecking(true);
    try {
     const latest=await ctx.api.call<OfferSegment[]>('/v1/provider/offer-segments',{fresh:true,signal:controller.signal});
     if(controller.signal.aborted)return;
     const changed=d.segment_ids.some(id=>{
      const before=segments.find(group=>group.id===id);
      const after=latest.find(group=>group.id===id);
      return !before||!after||!Number.isSafeInteger(after.version)||after.version<1||
       !Number.isSafeInteger(after.count)||after.count<1||before.version!==after.version||before.count!==after.count||
       latest.filter(group=>group.id===id).length!==1;
     });
     setSegments(latest);
     if(changed){
      patch({segment_ids:[]});
      setStep(2);
      setError(new Error('گروه مشتریان تغییر کرده است. مخاطبان را دوباره انتخاب کن.'));
      return;
     }
    } catch {
     if(!controller.signal.aborted)setError(new Error('بررسی گروه انجام نشد. دوباره تلاش کن.'));
     return;
    } finally {
     if(preflight.current===controller){preflight.current=null;setChecking(false)}
    }
   }
  }
  if(!d.name.trim()){setError(new Error('عنوان پیشنهاد را وارد کن.'));setStep(1);return};if(d.audience==='assigned'&&!offer&&!recipients.length){setError(new Error('حداقل یک مشتری انتخاب کن.'));setStep(2);return};if(d.audience==='segment'&&!d.segment_ids.length){setError(new Error('گروه مشتریان را انتخاب کن.'));setStep(2);return};if(offer?.definition.status==='active'&&!cmd.unknown&&!window.confirm('این پیشنهاد فعال است. تغییرات ذخیره‌شده از همین حالا برای رزروهای تازه اعمال می‌شوند. ذخیره می‌کنی؟'))return;const path='/v1/provider/offers'+(offer?'/'+offer.id:'');const body={definition:{...d,status:publish?'active':offer?.definition.status??'draft'},client_ids:d.audience==='assigned'?recipients:[]};savingSegment.current=false;if(await cmd.run(path,{method:offer?'PUT':'POST',body,...(offer?{version:offer.version}:{})})){setSavedDraft(!publish);onSaved()}}
 const savingSegment=useRef(false);
 async function finishSegment(){
  savingSegment.current=false;
  setSegmentName('');
  setSavedDraft(true);
  try{setSegments(await ctx.api.call<OfferSegment[]>('/v1/provider/offer-segments',{fresh:true}))}
  catch(e){if(e instanceof Error)setError(e)}
 }
 async function saveSegment(){
  if(blocked)return;
  setError(null);
  if(!segmentName.trim()||!recipients.length){setError(new Error('نام گروه و حداقل یک مشتری لازم است.'));return}
  savingSegment.current=true;
  if(await cmd.run('/v1/provider/offer-segments',{method:'POST',body:{id:'',name:segmentName,version:0,count:recipients.length,client_ids:recipients}}))await finishSegment();
 }
 async function retrySave(){
  if(await cmd.retry()){
   if(savingSegment.current)await finishSegment();
   else onSaved();
  }
 }
 function setRule(index:number,next:Partial<OfferRule>){patch({rules:d.rules.map((r,i)=>i===index?{...r,...next}:r)})}
 const sample=services.find(s=>!d.service_ids.length||d.service_ids.includes(s.id)),gross=BigInt(sample?.price_rial??'0'),value=/^\d+$/.test(d.discount.value)?BigInt(d.discount.value):0n;
 let saving=d.discount.type==='percentage'?((gross*value+500n)/1000n)*10n:value;if(saving>gross)saving=gross;if(d.discount.cap_rial!=='0'&&/^\d+$/.test(d.discount.cap_rial)&&saving>BigInt(d.discount.cap_rial))saving=BigInt(d.discount.cap_rial);
 return <Dialog open onOpenChange={open=>{if(!open)close()}}><DialogContent className="offer-wizard" allowBackdropClose={!dirty && !blocked} onEscapeKeyDown={e=>{if(blocked)e.preventDefault()}}><DialogTitle>{offer?'ویرایش پیشنهاد':'ساخت پیشنهاد'}</DialogTitle><DialogDescription>{steps[step]} · مرحلهٔ {(step+1).toLocaleString('fa-IR')} از ۶</DialogDescription><ol className="offer-wizard-steps" aria-label="پیشرفت ساخت پیشنهاد">{steps.map((name,i)=><li key={name} data-current={i<=step} aria-current={i===step?'step':undefined}><span className="sr-only">{name}</span></li>)}</ol><RequestState error={error}/><RequestState error={cmd.error}/>
 <form onSubmit={e=>{e.preventDefault();if(!blocked&&step<5){setError(null);setStep(s=>s+1)}}}><fieldset disabled={blocked} className="offer-form-section">
 {step===0?<><div className="offers-filters" role="group" aria-label="دستهٔ الگو">{Object.entries(categories).map(([key,label])=><button type="button" key={key} aria-pressed={category===key} onClick={()=>setCategory(key)}>{label}</button>)}</div><label>جست‌وجوی الگو<input value={search} onChange={e=>setSearch(e.target.value)} placeholder="تولد، نوروز، وفاداری…"/></label><div className="offer-template-grid">{templates.filter(t=>t.enabled&&(category==='all'||t.definition.category===category)&&t.title.includes(search)).map(t=><button className="offer-template" type="button" key={t.id} onClick={()=>selectTemplate(t)}><span className="offer-symbol"><TemplateIcon name={t.icon}/></span><span><b>{t.title}</b><small>{t.description}</small><small>{discountLabel(t.definition.discount)}</small></span></button>)}</div><Button type="button" variant="outline" onClick={()=>{const next=copyJSON((templates.find(t=>t.id==='first_visit')??templates[0]).definition);next.name='';next.description='';next.message='';next.rules=[];next.template_id='';next.category='promotion';setDefinition(next);setStep(1)}}>شروع از صفر</Button></>:null}
 {step===1?<><label>عنوان پیشنهاد<input value={d.name} maxLength={100} required onChange={e=>patch({name:e.target.value})}/></label><label>توضیح کوتاه<textarea value={d.description} maxLength={500} rows={2} onChange={e=>patch({description:e.target.value})}/></label><div className="offer-two-columns"><label>نوع تخفیف<select value={d.discount.type} onChange={e=>patch({discount:{...d.discount,type:e.target.value as 'percentage'|'fixed',value:e.target.value==='percentage'?'30':'100000'}})}><option value="percentage">درصدی</option><option value="fixed">مبلغ ثابت</option></select></label>{d.discount.type==='percentage'?<label>درصد تخفیف<input inputMode="numeric" type="number" min={1} max={100} required value={d.discount.value} onChange={e=>patch({discount:{...d.discount,value:digits(e.target.value)}})}/></label>:<AmountInput label="مبلغ تخفیف (تومان)" value={d.discount.value} onChange={value=>patch({discount:{...d.discount,value}})}/>}</div>{d.template_id==='spend_more'||d.discount.tiers?.length?<details open><summary>پله‌های تخفیف</summary>{(d.discount.tiers??[]).map((tier,i)=><div className="offer-two-columns" key={i}><AmountInput label="حداقل مبلغ این پله (تومان)" value={tier.minimum_rial} onChange={v=>patch({discount:{...d.discount,tiers:d.discount.tiers?.map((x,j)=>j===i?{...x,minimum_rial:v}:x)}})}/><label>تخفیف این پله{d.discount.type==='percentage'?' (درصد)':' (ریال)'}<input required inputMode="numeric" value={tier.value} onChange={e=>patch({discount:{...d.discount,tiers:d.discount.tiers?.map((x,j)=>j===i?{...x,value:digits(e.target.value)}:x)}})}/></label></div>)}<p className="offer-help">حداقل مبلغ پله‌ها باید از کم به زیاد باشد. آخرین پلهٔ واجد شرایط اعمال می‌شود.</p><Button variant="outline" type="button" disabled={(d.discount.tiers?.length??0)>=10} onClick={()=>{const last=d.discount.tiers?.at(-1);patch({discount:{...d.discount,tiers:[...(d.discount.tiers??[]),{minimum_rial:String(BigInt(last?.minimum_rial??'0')+5000000n),value:d.discount.value}]}})}}>افزودن پله</Button></details>:null}<h3>خدمات مشمول</h3><p className="offer-help">اگر خدمتی انتخاب نکنی، همهٔ خدمات فعال مشمول‌اند.</p>{services.map(s=><label className="offer-check" key={s.id}><input type="checkbox" checked={d.service_ids.includes(s.id)} onChange={()=>patch({service_ids:toggle(d.service_ids,s.id),excluded_service_ids:d.excluded_service_ids.filter(id=>id!==s.id)})}/><span>{s.name}<small>{money(s.price_rial)}</small></span></label>)}
 <details><summary>سقف تخفیف و محدودیت مبلغ</summary><div className="offer-form-section"><AmountInput label="سقف تخفیف (تومان؛ صفر یعنی بدون سقف)" value={d.discount.cap_rial} onChange={value=>patch({discount:{...d.discount,cap_rial:value||'0'}})}/><AmountInput label="حداقل مبلغ خدمات مشمول (تومان)" value={d.discount.minimum_rial} onChange={value=>patch({discount:{...d.discount,minimum_rial:value||'0'}})}/><h3>خدمات مستثنا</h3>{services.map(s=><label className="offer-check" key={s.id}><input type="checkbox" checked={d.excluded_service_ids.includes(s.id)} onChange={()=>patch({excluded_service_ids:toggle(d.excluded_service_ids,s.id),service_ids:d.service_ids.filter(id=>id!==s.id)})}/>{s.name}</label>)}</div></details>
 {d.template_id==='every_nth'?<label>زمان دریافت هدیه<select value={d.reward.kind==='none'?'nth':'after'} onChange={e=>{if(e.target.value==='nth'){patch({reward:{...d.reward,kind:'none'},rules:[{type:'COMPLETED_VISIT_COUNT',count:d.reward.count||3,mode:'nth'}]})}else{patch({reward:{...d.reward,kind:'visits',count:d.rules[0]?.count||3,repeat:true},rules:[]})}}}><option value="nth">تخفیف روی خود نوبت چندم</option><option value="after">هدیه بعد از تکمیل مراجعه‌ها، برای رزرو بعدی</option></select></label>:null}
 {d.reward.kind!=='none'?<div className="offer-rule"><h3>شرایط دریافت هدیه</h3>{['visits','monthly'].includes(d.reward.kind)?<label>تعداد مراجعهٔ انجام‌شده<input type="number" min={1} max={10000} required value={d.reward.count} onChange={e=>patch({reward:{...d.reward,count:Number(e.target.value)}})}/></label>:d.reward.kind==='spend'?<AmountInput label="آستانهٔ دریافتی واقعی گذشته (تومان)" value={d.reward.amount_rial} onChange={v=>patch({reward:{...d.reward,amount_rial:v}})}/>:null}<label>اعتبار هدیه پس از دریافت (روز)<input type="number" min={1} max={365} value={d.reward.valid_days} onChange={e=>patch({reward:{...d.reward,valid_days:Number(e.target.value)}})}/></label><label className="offer-check"><input type="checkbox" checked={d.reward.repeat} onChange={e=>patch({reward:{...d.reward,repeat:e.target.checked}})}/>صدور مجدد در هر مرحلهٔ بعدی</label>{d.reward.kind==='monthly'?<p className="offer-help">پیشرفت در آغاز هر ماه شمسی به وقت تهران از نو شمرده می‌شود؛ هدیهٔ کسب‌شده تا تاریخ اعتبار خودش محفوظ است.</p>:null}</div>:null}
 {d.rules.map((r,i)=>ruleNames[r.type]?<div className="offer-rule" key={i}><h3>{ruleNames[r.type]}</h3>{r.count!==undefined?<label>{r.type==='MAX_CAPACITY_PERCENT'?'درصد ظرفیت':r.type==='COMPLETED_VISIT_COUNT'?'تعداد مراجعه':'مقدار شرط'}<input type="number" min={1} max={r.type==='MAX_CAPACITY_PERCENT'?100:10000} required value={r.count} onChange={e=>setRule(i,{count:Number(e.target.value)})}/></label>:null}{r.amount_rial!==undefined?<AmountInput label="مبلغ شرط (تومان)" value={r.amount_rial} onChange={v=>setRule(i,{amount_rial:v})}/>:null}{r.type==='BIRTHDAY_WINDOW'||r.type==='ANNIVERSARY_WINDOW'?<label>بازه<select value={r.mode} onChange={e=>setRule(i,{mode:e.target.value})}><option value="day">همان روز</option><option value="week">سه روز قبل تا سه روز بعد</option><option value="month">همان ماه شمسی</option></select></label>:null}{['BUNDLE_SERVICES','SERVICE_INCLUDED'].includes(r.type)?services.map(s=><label className="offer-check" key={s.id}><input type="checkbox" checked={r.ids?.includes(s.id)??false} onChange={()=>setRule(i,{ids:toggle(r.ids??[],s.id)})}/>{s.name}</label>):null}</div>:null)}
 {['bundle','addon'].includes(d.template_id)&&!d.rules.some(r=>r.type==='BUNDLE_SERVICES')?<Button type="button" variant="outline" onClick={()=>patch({rules:[...d.rules,{type:'BUNDLE_SERVICES',ids:services.slice(0,2).map(s=>s.id)}]})}>انتخاب خدمات پکیج</Button>:null}
 <p className="offer-help">نمونه برای {sample?.name??'خدمت منتخب'}: {money(String(gross))} ← {money(String(gross-saving))}؛ مبلغ قطعی در رزرو محاسبه می‌شود.</p></>:null}
 {step===2?<><label>این پیشنهاد برای چه کسانی است؟<select value={d.audience} onChange={e=>changeAudience(e.target.value as OfferDefinition['audience'])}><option value="everyone">همه</option><option value="assigned">مشتریان منتخب</option><option value="segment">گروه ذخیره‌شده</option><option value="rules">مشتریان دارای شرایط الگو</option></select></label>{d.audience==='assigned'?<><AudiencePicker ctx={ctx} selected={recipients} onChange={setRecipients}/>{offer?<p className="offer-help">انتخاب‌های این بخش به دریافت‌کنندگان قبلی اضافه می‌شوند. برای لغو یک دسترسی، بخش دریافت‌کنندگان را باز کن.</p>:null}<details><summary>ذخیرهٔ این انتخاب به عنوان گروه</summary><label>نام گروه<input value={segmentName} maxLength={100} onChange={e=>setSegmentName(e.target.value)}/></label><Button type="button" variant="outline" onClick={()=>void saveSegment()}>ذخیرهٔ گروه مشتریان</Button>{savedDraft?<p role="status">گروه ذخیره شد.</p>:null}</details></>:d.audience==='segment'?<>{segments.map(s=><label className="offer-check" key={s.id}><input type="checkbox" checked={d.segment_ids.includes(s.id)} onChange={()=>patch({segment_ids:toggle(d.segment_ids,s.id)})}/>{s.name} · {s.count.toLocaleString('fa-IR')} مشتری</label>)}{!segments.length?<p className="offer-help">ابتدا مشتریان منتخب را انتخاب کن و آن‌ها را با یک نام ذخیره کن.</p>:null}</>:<p className="offer-help">{d.rules.length||d.reward.kind!=='none'?'شرایط همین الگو و سوابق واقعی مجموعه، واجد شرایط بودن را تعیین می‌کنند.':'همهٔ مشتریان با هویت تأییدشده و رعایت محدودیت استفاده می‌توانند رزرو کنند.'}</p>}
 <div className="offer-two-columns"><label>حداکثر استفادهٔ هر مشتری<input type="number" min={1} max={10000} value={d.per_customer_limit} onChange={e=>patch({per_customer_limit:Number(e.target.value)})}/></label><label>حداکثر کل رزروها (صفر: بدون سقف)<input type="number" min={0} max={1000000} value={d.global_limit} onChange={e=>patch({global_limit:Number(e.target.value)})}/></label></div><label>از نو شمردن محدودیت استفاده<select value={d.usage_period} onChange={e=>patch({usage_period:e.target.value as OfferDefinition['usage_period']})}><option value="lifetime">در تمام مدت پیشنهاد</option><option value="jalali_month">در هر ماه شمسی</option><option value="assignment">برای هر هدیه یا اختصاص تازه</option></select></label><AmountInput label="بودجهٔ کل تخفیف (تومان؛ صفر: بدون سقف)" value={d.budget_rial} onChange={v=>patch({budget_rial:v||'0'})}/></>:null}
 {step===3?<><h3>زمان شروع و پایان پیشنهاد</h3><p className="offer-help">با خالی گذاشتن شروع، پیشنهاد از زمان انتشار فعال است. پایان پیشنهاد تا لحظهٔ تأیید رزرو بررسی می‌شود.</p><div className="offer-two-columns"><DatePicker label="تاریخ شروع" value={dayOf(d.schedule.starts_at)} min={today()} onChange={v=>patch({schedule:{...d.schedule,starts_at:timestamp(v,timeOf(d.schedule.starts_at))}})}/><TimePicker label="ساعت شروع" value={timeOf(d.schedule.starts_at)} onChange={v=>patch({schedule:{...d.schedule,starts_at:timestamp(dayOf(d.schedule.starts_at)||today(),v)}})}/></div>{d.schedule.starts_at?<Button type="button" variant="ghost" onClick={()=>patch({schedule:{...d.schedule,starts_at:null}})}>شروع از زمان انتشار</Button>:null}<div className="offer-two-columns"><DatePicker label="تاریخ انقضا" value={dayOf(d.schedule.expires_at)} min={dayOf(d.schedule.starts_at)||today()} onChange={v=>patch({schedule:{...d.schedule,expires_at:timestamp(v,d.schedule.expires_at?timeOf(d.schedule.expires_at):'23:55')}})}/><TimePicker label="ساعت پایان" value={d.schedule.expires_at?timeOf(d.schedule.expires_at):'23:55'} onChange={v=>patch({schedule:{...d.schedule,expires_at:timestamp(dayOf(d.schedule.expires_at)||today(),v)}})}/></div>{d.schedule.expires_at?<Button type="button" variant="ghost" onClick={()=>patch({schedule:{...d.schedule,expires_at:null}})}>بدون تاریخ پایان</Button>:null}{d.audience==='assigned'||d.schedule.relative_days>0?<label>اعتبار هر پیشنهاد از زمان اختصاص (روز؛ صفر: تا پایان کمپین)<input type="number" min={0} max={365} value={d.schedule.relative_days} onChange={e=>patch({schedule:{...d.schedule,relative_days:Number(e.target.value)}})}/></label>:null}
 <details open={d.category==='scheduling'}><summary>روزها و ساعت‌های نوبت مشمول</summary><div className="offer-form-section"><p className="offer-help">هیچ روز انتخاب‌شده یعنی همهٔ روزها. تمام مدت نوبت باید داخل بازه باشد.</p><div className="offers-filters">{weekdays.map(day=><label className="offer-check" key={day.day}><input type="checkbox" checked={d.schedule.weekdays.includes(day.day)} onChange={()=>patch({schedule:{...d.schedule,weekdays:d.schedule.weekdays.includes(day.day)?d.schedule.weekdays.filter(x=>x!==day.day):[...d.schedule.weekdays,day.day]}})}/>{day.name}</label>)}</div>{d.schedule.hours.map((w,i)=><div className="offer-two-columns" key={i}><TimePicker label="نوبت از ساعت" value={w.start} onChange={v=>patch({schedule:{...d.schedule,hours:d.schedule.hours.map((x,j)=>j===i?{...x,start:v}:x)}})}/><TimePicker label="نوبت تا ساعت" value={w.end} onChange={v=>patch({schedule:{...d.schedule,hours:d.schedule.hours.map((x,j)=>j===i?{...x,end:v}:x)}})}/></div>)}<Button variant="outline" type="button" onClick={()=>patch({schedule:{...d.schedule,hours:d.schedule.hours.length?[]:[{start:'10:00',end:'13:00'}]}})}>{d.schedule.hours.length?'بدون محدودیت ساعت':'تعیین ساعت‌های مشمول'}</Button><div className="offer-two-columns"><DatePicker label="اولین روز نوبت مشمول" value={dayOf(d.schedule.appointment_from)} min={today()} onChange={v=>patch({schedule:{...d.schedule,appointment_from:timestamp(v,timeOf(d.schedule.appointment_from))}})}/><TimePicker label="آغاز بازهٔ نوبت" value={timeOf(d.schedule.appointment_from)} onChange={v=>patch({schedule:{...d.schedule,appointment_from:timestamp(dayOf(d.schedule.appointment_from)||today(),v)}})}/><DatePicker label="آخرین روز نوبت مشمول" value={dayOf(d.schedule.appointment_until)} min={dayOf(d.schedule.appointment_from)||today()} onChange={v=>patch({schedule:{...d.schedule,appointment_until:timestamp(v,d.schedule.appointment_until?timeOf(d.schedule.appointment_until):'23:55')}})}/><TimePicker label="پایان بازهٔ نوبت" value={timeOf(d.schedule.appointment_until)} onChange={v=>patch({schedule:{...d.schedule,appointment_until:timestamp(dayOf(d.schedule.appointment_until)||today(),v)}})}/></div></div></details></>:null}
 {step===4?<><label>پیام برای مشتری<textarea rows={3} maxLength={500} value={d.message} onChange={e=>patch({message:e.target.value})}/></label><label className="offer-check"><input type="checkbox" disabled={d.audience==='assigned'} checked={d.visibility.public} onChange={e=>patch({visibility:{...d.visibility,public:e.target.checked}})}/>نمایش عمومی پیشنهاد</label>{d.audience==='assigned'?<p className="offer-help">تخفیف اختصاصی فقط پس از ورود همان مشتری دیده می‌شود.</p>:null}<label className="offer-check"><input type="checkbox" checked={d.visibility.profile} onChange={e=>patch({visibility:{...d.visibility,profile:e.target.checked}})}/>نمایش در صفحهٔ مجموعه</label><label className="offer-check"><input type="checkbox" checked={d.visibility.badge} onChange={e=>patch({visibility:{...d.visibility,badge:e.target.checked}})}/>نشان ویژه کنار معرفی مجموعه</label><label>ظاهر نشان<select value={d.visibility.style} onChange={e=>patch({visibility:{...d.visibility,style:e.target.value as 'gift'|'seasonal'|'clock'}})}><option value="gift">هدیه</option><option value="seasonal">جشنواره</option><option value="clock">زمان ویژه</option></select></label><label>متن نشان<input maxLength={60} value={d.visibility.badge_text} placeholder="مثلاً ۳۰٪ تخفیف اولین نوبت" onChange={e=>patch({visibility:{...d.visibility,badge_text:e.target.value}})}/></label><label className="offer-check"><input type="checkbox" checked={d.visibility.featured} onChange={e=>patch({visibility:{...d.visibility,featured:e.target.checked}})}/>پیشنهاد برجسته در صفحهٔ مجموعه</label><label className="offer-check"><input type="checkbox" checked={d.notify} onChange={e=>patch({notify:e.target.checked})}/>خبررسانی در بخش پیشنهادهای مشتری</label><p className="offer-help">مشتری می‌تواند خبررسانی را خاموش کند. پیامک تبلیغاتی از ابزار پیامک، با رضایت مشتری و اعتبار مجموعه ارسال می‌شود.</p><details><summary>رفتار استفاده</summary><div className="offer-form-section"><label className="offer-check"><input type="checkbox" checked={!d.manual_selection} onChange={e=>patch({manual_selection:!e.target.checked})}/>اعمال خودکار بهترین تخفیف</label><label>پس از لغو نوبت<select value={d.cancellation_policy} onChange={e=>patch({cancellation_policy:e.target.value as 'restore'|'consume'})}><option value="restore">فرصت استفاده برگردد</option><option value="consume">استفادهٔ تأییدشده مصرف‌شده بماند</option></select></label><label>اولویت در تخفیف‌های برابر<input type="number" min={0} max={100} value={d.priority} onChange={e=>patch({priority:Number(e.target.value)})}/></label></div></details></>:null}
 {step===5?<><section className="offer-preview" aria-label="پیش‌نمایش پیشنهاد"><span className="business-offer-badge"><Gift size={16}/>{d.visibility.badge_text||discountLabel(d.discount)}</span><h3>{d.name}</h3><p>{d.message||d.description}</p><small>{d.audience==='assigned'?recipients.length.toLocaleString('fa-IR')+' مشتری منتخب':d.audience==='segment'?'گروه مشتریان منتخب':'مشتریان واجد شرایط'}</small>
 {d.audience==='segment'&&segments.filter(group=>d.segment_ids.includes(group.id)).map(group=>
  <p key={group.id}>{group.name} · {group.count.toLocaleString('fa-IR')} مشتری</p>)}
 {d.audience==='assigned'&&offer&&<p>این انتخاب‌ها به مخاطبان قبلی اضافه می‌شوند.</p>}
 <p>شروع به وقت تهران · {offerDate(d.schedule.starts_at,'هنگام انتشار')}</p>
 <p>پایان به وقت تهران · {offerDate(d.schedule.expires_at,'بدون تاریخ پایان ثابت')}</p>
 {d.schedule.relative_days>0&&<p>مدت اعتبار · {d.schedule.relative_days.toLocaleString('fa-IR')} روز</p>}
 <p className="offer-help">{d.service_ids.length?services.filter(s=>d.service_ids.includes(s.id)).map(s=>s.name).join('، '):'همهٔ خدمات فعال'} · سقف استفادهٔ هر مشتری: {d.per_customer_limit.toLocaleString('fa-IR')}</p><div className="offer-performance"><div><span>نمونهٔ قیمت {sample?.name}</span><strong><del>{money(String(gross))}</del> ← {money(String(gross-saving))}</strong></div><div><span>صرفه‌جویی نمونه</span><strong>{money(String(saving))}</strong></div></div><p className="offer-help">این یک مثال نمایشی است. مبلغ و شرایط قطعی بر اساس خدمات، زمان و هویت مشتری در رزرو محاسبه می‌شود.</p></section>{d.discount.type==='percentage'&&Number(d.discount.value)>=50&&d.audience==='everyone'&&!d.global_limit&&d.budget_rial==='0'?<p className="offer-warning">این تخفیف برای همه و بدون سقف کل است. برای کنترل هزینه می‌توانی محدودیت استفاده یا بودجه تعیین کنی.</p>:null}{d.template_id&&templates.find(t=>t.id===d.template_id)?.needs_dates&&(!d.schedule.starts_at||!d.schedule.expires_at)?<p className="offer-warning">برای این جشنواره، تاریخ شروع و پایان را در مرحلهٔ زمان‌بندی انتخاب کن.</p>:null}</>:null}
 </fieldset><div className="offer-wizard-footer"><Button type="button" variant="outline" disabled={blocked||step===0} onClick={()=>{setError(null);setStep(s=>s-1)}}><ChevronRight size={16}/>قبلی</Button>{step>0?<Button type="button" variant="ghost" disabled={blocked||!d.name.trim()} onClick={()=>void save(false)}>{offer&&offer.definition.status!=='draft'?'ذخیرهٔ تغییرات '+(offer.definition.status==='active'?'فعال':'پیشنهاد'):'ذخیرهٔ پیش‌نویس'}</Button>:null}{cmd.unknown?<Button type="button" disabled={cmd.busy} onClick={()=>void retrySave()}>{savingSegment.current?'بررسی ذخیرهٔ گروه':'بررسی همان درخواست ذخیره'}</Button>:step>0?<Button type={step===5?'button':'submit'} onClick={step===5?()=>void save(true):undefined} disabled={blocked} loading={cmd.busy||checking}>{step===5?(offer?.definition.status==='active'?'ذخیره و اعمال تغییرات':'انتشار پیشنهاد'):'ادامه'}<ChevronLeft size={16}/></Button>:null}</div></form></DialogContent></Dialog>
}
function AudiencePicker({ctx,selected,onChange}:{ctx:ProviderContext;selected:string[];onChange:(ids:string[])=>void}){
 const [kind,setKind]=useState('all'),[search,setSearch]=useState(''),[page,setPage]=useState<OfferAudiencePage>({items:[],next_cursor:'',total:0}),[error,setError]=useState<Error|null>(null),[busy,setBusy]=useState(false),read=useRef<AbortController|null>(null);
 async function load(cursor=''){read.current?.abort();const controller=new AbortController();read.current=controller;setBusy(true);setError(null);try{const v=await ctx.api.call<OfferAudiencePage>('/v1/provider/offer-audience?'+new URLSearchParams({kind,q:contactQuery(search),cursor}),{fresh:true,signal:controller.signal});if(!controller.signal.aborted)setPage(old=>({...v,items:cursor?[...old.items,...v.items]:v.items}))}catch(e){if(!controller.signal.aborted&&e instanceof Error&&e.name!=='AbortError')setError(e)}finally{if(read.current===controller)setBusy(false)}}
 useEffect(()=>{
  setBusy(true);
  setError(null);
  setPage({items:[],next_cursor:'',total:0});
  const t=setTimeout(()=>void load(),200);return()=>{clearTimeout(t);read.current?.abort()}},[kind,search]); // eslint-disable-line react-hooks/exhaustive-deps
 async function all(){
  if(busy||!page.total)return;
  read.current?.abort();
  const controller=new AbortController();
  read.current=controller;
  setBusy(true);
  setError(null);
  const incomplete=new Error('فهرست مخاطبان کامل دریافت نشد.');
  try {
   const ids=new Set<string>(), seen=new Set<string>();
   let cursor='';
   do {
    if(seen.has(cursor))throw incomplete;
    seen.add(cursor);
    const params=new URLSearchParams({kind,q:contactQuery(search),cursor});
    const result=await ctx.api.call<OfferAudiencePage>('/v1/provider/offer-audience?'+params,{fresh:true,signal:controller.signal});
    if(controller.signal.aborted)return;
    if(result.total!==page.total||!result.items.length||typeof result.next_cursor!=='string')throw incomplete;
    for(const item of result.items){
     if(!item.id||ids.has(item.id)||ids.size>=page.total)throw incomplete;
     ids.add(item.id);
    }
    cursor=result.next_cursor;
   }while(cursor);
   if(ids.size!==page.total)throw incomplete;
   const combined=new Set([...selected,...ids]);
   if(combined.size>10000)throw new Error('حداکثر ۱۰ هزار مشتری را در یک پیشنهاد انتخاب کن.');
   onChange([...combined]);
  }catch(e){
   if(!controller.signal.aborted&&e instanceof Error)setError(e);
  }finally{
   if(read.current===controller)setBusy(false);
  }
 }
 return <><div className="offer-two-columns"><label>نام یا شمارهٔ کامل مشتری<input dir="auto" maxLength={100} value={search} onChange={e=>setSearch(e.target.value)} placeholder="جست‌وجو در دفتر مشتریان"/></label><label>گروه هوشمند<select value={kind} onChange={e=>setKind(e.target.value)}>{Object.entries({all:'همهٔ مشتریان',new:'تازه‌وارد',once:'یک مراجعه',frequent:'پرتکرار',vip:'ویژه؛ ده مراجعه یا بیشتر',inactive:'بدون مراجعه در ۶۰ روز اخیر',birthday:'متولد این ماه شمسی',milestone:'یک نوبت تا هدیهٔ پنجم'}).map(([k,l])=><option key={k} value={k}>{l}</option>)}</select></label></div><RequestState error={error} retry={()=>void load()}/><div className="offer-recipients" aria-busy={busy}>{page.items.map(c=><label className="offer-check offer-recipient" key={c.id}><input type="checkbox" disabled={busy} checked={selected.includes(c.id)} onChange={()=>onChange(toggle(selected,c.id))}/><span><bdi>{c.name}</bdi><small>{c.completed.toLocaleString('fa-IR')} مراجعه · {c.active_offers.toLocaleString('fa-IR')} پیشنهاد فعال</small></span></label>)}{!page.items.length&&!busy&&!error?<p className="offer-help">مشتری مطابق این فیلتر پیدا نشد.</p>:null}{busy?<p role="status">در حال خواندن مشتریان…</p>:null}</div><p className="offer-help">{selected.length.toLocaleString('fa-IR')} انتخاب‌شده · {page.total.toLocaleString('fa-IR')} مشتری مطابق فیلتر</p><div className="offer-tile-actions"><Button variant="outline" type="button" disabled={busy||!!error||!page.total||page.total>10000} onClick={()=>void all()}>انتخاب همهٔ نتایج فیلتر</Button>{page.next_cursor?<Button type="button" variant="outline" disabled={busy} onClick={()=>void load(page.next_cursor)}>مشتریان بیشتر</Button>:null}</div></>
}
