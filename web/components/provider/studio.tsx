"use client";
import {readDraft,writeDraft} from '@/lib/setup/draft';
import {useEffect,useState} from 'react';
import {commandKey} from '@/lib/api/client';
import type {StudioQuestion,Workspace} from '@/lib/api/contract';
import type {ProviderContext} from './shell';
import './studio.css';

const starter:StudioQuestion[]=['محل اجرای طرح کجاست؟','اندازه تقریبی چند سانتی‌متر است؟','چه سبک یا رنگی مدنظر دارید؟','چه روزهایی برایتان مناسب است؟'].map((label,i)=>({id:'q'+i,label,kind:'short',required:i<2}));
const fields={name:'نام استودیو',owner_name:'نام هنرمند',neighborhood:'محله',address:'نشانی'};
const days=['یکشنبه','دوشنبه','سه‌شنبه','چهارشنبه','پنجشنبه','جمعه','شنبه'];

export default function Studio({workspace:w,setWorkspace,api,profile}:ProviderContext){
 const key='studio:'+profile.id+':'+w.id+':'+w.version;
 const [stored]=useState(()=>readDraft(key,{doc:w.document,questions:w.document.studio_form?.questions??starter}));
 const [doc,setDoc]=useState(stored.doc);
 const [questions,set]=useState(stored.questions);
 useEffect(()=>{writeDraft(key,doc===w.document&&questions===(doc.studio_form?.questions??starter)?undefined:{doc,questions})},[key,w.document,doc,questions]);
 const [confirmed,confirm]=useState(false),[busy,lock]=useState(false),[notice,say]=useState('');
 function change(next:StudioQuestion[]){set(next);confirm(false);say('')}
 function patch(id:string,delta:Partial<StudioQuestion>){change(questions.map(q=>q.id===id?{...q,...delta}:q))}
 function move(i:number,j:number){const next=[...questions];next.splice(j,0,...next.splice(i,1));change(next)}
 async function save(){
 if(busy||!confirmed)return;
 lock(true);say('');
 try{
 const body={published:true,document:{...doc,studio_form:{version:doc.studio_form?.version??0,confirmed,questions}}};
 const result=await api.call<Workspace>('/v1/provider/workspace',{method:'POST',key:commandKey(),version:w.version,body});
 writeDraft(key);setWorkspace(result);setDoc(result.document);set(result.document.studio_form?.questions??starter);say('صفحه و پرسش‌ها منتشر شدند.');
 }catch{say('انتشار انجام نشد. اطلاعات، ساعت کاری و آخرین نسخه را بررسی کن.')}finally{lock(false)}
 }
 return <main className="studio-editor" id="main" dir="rtl">
 <nav><a href="/provider/calendar/?request=list">درخواست‌ها</a><a href="/provider/calendar/">تقویم</a><a href="/provider/subscription/">اشتراک</a></nav>
 <h1>پرسش‌های طراحی</h1>
 <p>تصویر طرح یا نمونه‌ای که در نظر دارید را بارگذاری کنید · الزامی و خصوصی</p>
 <form onSubmit={e=>{e.preventDefault();void save()}}><fieldset disabled={busy}>
 {questions.map((q,i)=><section key={q.id}>
 <label>پرسش {i+1}<input required maxLength={160} value={q.label} onChange={e=>patch(q.id,{label:e.target.value})}/></label>
 <select aria-label={'نوع پاسخ '+(i+1)} value={q.kind} onChange={e=>patch(q.id,{kind:e.target.value as StudioQuestion['kind'],choices:undefined})}><option value="short">پاسخ کوتاه</option><option value="long">توضیح بلند</option><option value="choice">تک‌انتخابی</option></select>
 {q.kind==='choice'&&<label>۲ تا ۱۰ گزینه، هر کدام در یک سطر<textarea required value={q.choices?.join('\n')??''} onChange={e=>patch(q.id,{choices:e.target.value.split('\n')})}/></label>}
 <label><input type="checkbox" checked={q.required} onChange={e=>patch(q.id,{required:e.target.checked})}/> الزامی</label>
 <div><button type="button" disabled={!i} onClick={()=>move(i,i-1)}>بالاتر</button><button type="button" disabled={i===questions.length-1} onClick={()=>move(i,i+1)}>پایین‌تر</button><button type="button" disabled={questions.length===1} onClick={()=>change(questions.filter(x=>x.id!==q.id))}>حذف</button></div>
 </section>)}
 <button type="button" disabled={questions.length>=16} onClick={()=>change([...questions,{id:'q'+crypto.randomUUID(),kind:'short',label:'',required:false}])}>افزودن پرسش</button>
 <details><summary>پیش‌نمایش</summary>{questions.map(q=><p key={q.id}>{q.label} {q.required?'*':''} {q.choices?.join(' / ')}</p>)}</details>
 <h2>اطلاعات و ساعت کاری</h2>
 {(Object.keys(fields) as (keyof typeof fields)[]).map(k=><label key={k}>{fields[k]}<input required value={doc[k]} onChange={e=>setDoc({...doc,[k]:e.target.value})}/></label>)}
 {days.map((name,day)=>{
 const intervals=doc.week.find(v=>v.day===day)?.intervals??[];
 function update(next:typeof intervals){setDoc({...doc,week:[...doc.week.filter(v=>v.day!==day),{day,intervals:next}]})}
 return <div key={day}><label><input type="checkbox" checked={!!intervals.length} onChange={e=>update(e.target.checked?[{start:'10:00',end:'18:00'}]:[])}/> {name}</label>
 {intervals.map((v,i)=><div key={i}>{(['start','end'] as const).map(k=><input key={k} type="time" required aria-label={(k==='start'?'شروع ':'پایان ')+name} value={v[k]} onChange={e=>update(intervals.map((x,j)=>j===i?{...x,[k]:e.target.value}:x))}/>)}</div>)}</div>
 })}
 <label><input type="checkbox" checked={confirmed} onChange={e=>confirm(e.target.checked)}/> پرسش‌ها را تأیید می‌کنم</label>
 <button type="submit" disabled={!confirmed||!doc.week.some(d=>d.intervals.length)}>انتشار</button>
 <p role="status">{notice}</p></fieldset></form></main>
}
