"use client";
import {readDraft,writeDraft} from '@/lib/setup/draft';
import {useEffect,useRef,useState} from 'react';
import {commandKey,RequestError} from '@/lib/api/client';
import type {StudioQuestion,Workspace} from '@/lib/api/contract';
import type {ProviderContext} from './shell';
import {useLeaveGuard} from './use-leave-guard';
import './studio.css';

const starter:StudioQuestion[]=['محل اجرای طرح کجاست؟','اندازه تقریبی چند سانتی‌متر است؟','چه سبک یا رنگی مدنظر دارید؟','چه روزهایی برایتان مناسب است؟'].map((label,i)=>({id:'q'+i,label,kind:'short',required:i<2}));
const fields={name:'نام استودیو',owner_name:'نام هنرمند',neighborhood:'محله',address:'نشانی'};
const days=['یکشنبه','دوشنبه','سه‌شنبه','چهارشنبه','پنجشنبه','جمعه','شنبه'];

// API field order is immaterial. Question and interval order is meaningful.
function sameFields(a:unknown,b:unknown):boolean{
 if(a===b)return true;
 if(!a||!b||typeof a!=='object'||typeof b!=='object'||Array.isArray(a)!==Array.isArray(b))return false;
 return [...new Set([...Object.keys(a),...Object.keys(b)])].every(k=>
  sameFields((a as Record<string,unknown>)[k],(b as Record<string,unknown>)[k]));
}

export default function Studio({workspace:w,setWorkspace,api,profile}:ProviderContext){
 const [baseVersion,setBaseVersion]=useState(w.version);
 const key='studio:'+profile.id+':'+w.id+':'+baseVersion;
 type Draft={doc:Workspace['document'];questions:StudioQuestion[];pending?:{key:string;at:number}};
 const [stored]=useState(()=>readDraft<Draft>(key,{doc:w.document,questions:w.document.studio_form?.questions??starter}));
 const [recovery]=useState(()=>{
  const item=stored.pending;
  if(item && item.at<=Date.now() && Date.now()-item.at<30*60_000)return item;
 });
 const [doc,setDoc]=useState(stored.doc);
 const [questions,set]=useState(stored.questions);
 const changed=!sameFields(doc,w.document)||!sameFields(questions,doc.studio_form?.questions??starter);
 const [confirmed,confirm]=useState(!!recovery),[busy,lock]=useState(false),[notice,say]=useState(recovery?'نتیجهٔ انتشار مشخص نیست. فقط با انتخاب بررسی دوباره، همان درخواست ارسال می‌شود.':'');
 function change(next:StudioQuestion[]){set(next);confirm(false);say('')}
 function patch(id:string,delta:Partial<StudioQuestion>){change(questions.map(q=>q.id===id?{...q,...delta}:q))}
 function move(i:number,j:number){const next=[...questions];next.splice(j,0,...next.splice(i,1));change(next)}
 const sending=useRef(false);
 type Intent={body:Pick<Workspace,'document'|'published'>;version:number;key:string};
 function publication(id:string):Intent{
  return {key:id,version:baseVersion,body:{published:true,document:{...doc,studio_form:{version:doc.studio_form?.version??0,confirmed:true,questions}}}};
 }
 const [pending,setPending]=useState<Intent|null>(()=>recovery?publication(recovery.key):null);
 useEffect(()=>{
  if(!pending && !sending.current && baseVersion===w.version)writeDraft(key,changed?{doc,questions}:undefined);
 },[key,w.version,baseVersion,changed,doc,questions,pending]);
 const [conflict,setConflict]=useState<Workspace|null>(null);
 useLeaveGuard(changed||busy||!!pending);
 function adopt(result:Workspace,message:string){
  writeDraft(key);
  setBaseVersion(result.version);
  setWorkspace(result);
  setDoc(result.document);
  set(result.document.studio_form?.questions??starter);
  confirm(false);
  setPending(null);
  setConflict(null);
  say(message);
 }
 async function save(retry=false){
  if(w.version!==baseVersion||sending.current||!confirmed||conflict||Boolean(pending)!==retry)return;
  const intent=pending??publication(commandKey());
  // The pending UUID and the validated editable fields belong to the same revision.
  if(!retry)writeDraft(key,{doc,questions,pending:{key:intent.key,at:Date.now()}});
  sending.current=true;
  lock(true);
  say('');
  const path='/v1/provider/workspace';
  try{
   const result=await api.call<Workspace>(path,{method:'POST',...intent});
   if(result.id!==w.id||!result.published||!result.document?.studio_form?.confirmed||result.version<=intent.version)
    throw new Error('incomplete publication receipt');
   adopt(result,'صفحه و پرسش‌ها منتشر شدند.');
  }catch(error){
   const stale=error instanceof RequestError && [409,412].includes(error.status);
   if(error instanceof RequestError&&!error.outcomeUnknown&&!stale&&!retry&&error.code!=='command.in_flight'){
    writeDraft(key,changed?{doc,questions}:undefined);
    say('انتشار انجام نشد. اطلاعات و ساعت کاری را بررسی کن.');
    return;
   }
   setPending(intent);
   say('نتیجهٔ انتشار مشخص نیست. برای پیگیری همین درخواست، دوباره بررسی کن.');
   try{
    const current=await api.call<Workspace>(path,{signal:new AbortController().signal});
    if(current.id!==w.id||current.version<=intent.version)return;
    const form=current.document.studio_form;
    if(current.published&&form?.confirmed&&sameFields(
     {...current.document,studio_form:{...form,version:0}},
     {...intent.body.document,studio_form:{...intent.body.document.studio_form,version:0}}
    )){
     adopt(current,'صفحه و پرسش‌ها منتشر شدند.');
    }else{
     setConflict(current);
     say('نسخهٔ تازه‌ای روی سرور وجود دارد. تغییرات تو هنوز در فرم باقی مانده‌اند.');
    }
   }catch{/* Keep the original request available for explicit recovery. */}
  }finally{sending.current=false;lock(false)}
 }
 return <section className="studio-editor" aria-labelledby="studio-title" dir="rtl">
 <h1 id="studio-title">پرسش‌های طراحی</h1>
 <p>تصویر طرح یا نمونه‌ای که در نظر دارید را بارگذاری کنید · الزامی و خصوصی</p>
 <form aria-labelledby="studio-title" onSubmit={e=>{e.preventDefault();void save()}}><fieldset disabled={busy||!!pending||w.version!==baseVersion}>
 {questions.map((q,i)=><section key={q.id}>
 <label>پرسش {(i+1).toLocaleString('fa-IR')}<input dir="auto" required maxLength={160} value={q.label} onChange={e=>patch(q.id,{label:e.target.value})}/></label>
 <select aria-label={'نوع پاسخ '+(i+1)} value={q.kind} onChange={e=>patch(q.id,{kind:e.target.value as StudioQuestion['kind'],choices:undefined})}><option value="short">پاسخ کوتاه</option><option value="long">توضیح بلند</option><option value="choice">تک‌انتخابی</option></select>
 {q.kind==='choice'&&<label>۲ تا ۱۰ گزینه، هر کدام در یک سطر<textarea dir="auto" required value={q.choices?.join('\n')??''} onChange={e=>patch(q.id,{choices:e.target.value.split('\n')})}/></label>}
 <label><input type="checkbox" checked={q.required} onChange={e=>patch(q.id,{required:e.target.checked})}/> الزامی</label>
 <div><button type="button" disabled={!i} onClick={()=>move(i,i-1)}>بالاتر</button><button type="button" disabled={i===questions.length-1} onClick={()=>move(i,i+1)}>پایین‌تر</button><button type="button" disabled={questions.length===1} onClick={()=>change(questions.filter(x=>x.id!==q.id))}>حذف</button></div>
 </section>)}
 <button type="button" disabled={questions.length>=16} onClick={()=>change([...questions,{id:'q'+crypto.randomUUID(),kind:'short',label:'',required:false}])}>افزودن پرسش</button>
 <details><summary>پیش‌نمایش</summary>{questions.map(q=><p key={q.id}>{q.label} {q.required?'*':''} {q.choices?.join(' / ')}</p>)}</details>
 <h2>اطلاعات و ساعت کاری</h2>
 {(Object.keys(fields) as (keyof typeof fields)[]).map(k=><label key={k}>{fields[k]}<input dir="auto" required value={doc[k]} onChange={e=>setDoc({...doc,[k]:e.target.value})}/></label>)}
 {days.map((name,day)=>{
 const intervals=doc.week.find(v=>v.day===day)?.intervals??[];
 function update(next:typeof intervals){setDoc({...doc,week:[...doc.week.filter(v=>v.day!==day),{day,intervals:next}]})}
 return <div key={day}><label><input type="checkbox" checked={!!intervals.length} onChange={e=>update(e.target.checked?[{start:'10:00',end:'18:00'}]:[])}/> {name}</label>
 {intervals.map((v,i)=><div key={i}>{(['start','end'] as const).map(k=><input key={k} dir="ltr" type="time" required aria-label={(k==='start'?'شروع ':'پایان ')+name} value={v[k]} onChange={e=>update(intervals.map((x,j)=>j===i?{...x,[k]:e.target.value}:x))}/>)}</div>)}</div>
 })}
 <label><input type="checkbox" checked={confirmed} onChange={e=>confirm(e.target.checked)}/> پرسش‌ها را تأیید می‌کنم</label>
 <button type="submit" disabled={!confirmed||!doc.week.some(d=>d.intervals.length)}>انتشار</button>
 </fieldset></form>
 <p role="status">{notice}</p>
 {w.version!==baseVersion?<section>
  <h2>اطلاعات استودیو تغییر کرده است</h2>
  <p>برای جلوگیری از جایگزینی نسخهٔ تازه، انتشار متوقف شد. پیش‌نویس قبلی در فرم دیده می‌شود.</p>
  <button type="button" onClick={()=>adopt(w,'نسخهٔ تازه دریافت شد.')}>کنار گذاشتن تغییرات و دریافت نسخهٔ تازه</button>
 </section>:conflict?<section>
  <h2>نسخهٔ سرور</h2>
  <p>{conflict.document.name} · {conflict.document.address}</p>
  {conflict.document.studio_form?.questions.map(q=><p key={q.id}>{q.label}</p>)}
  <button type="button" onClick={()=>adopt(conflict,'نسخهٔ سرور جایگزین شد.')}>کنار گذاشتن تغییرات من و دریافت نسخهٔ سرور</button>
 </section>:pending?<button type="button" disabled={busy} onClick={()=>void save(true)}>بررسی دوبارهٔ انتشار</button>:changed?<button type="button" disabled={busy} onClick={()=>{
   if(!sending.current&&window.confirm('تغییرات ذخیره‌نشدهٔ استودیو حذف شوند؟'))adopt(w,'پیش‌نویس استودیو حذف شد.');
  }}>حذف پیش‌نویس استودیو</button>:null}</section>
}
