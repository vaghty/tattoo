"use client";
import Link from 'next/link';
import { Activity, useEffect, useRef, useState } from 'react';
import { Wallet } from 'lucide-react';
import { useSession } from '@/components/auth/session-provider';
import { OfflineReadPanel, useOfflineRead } from '@/components/auth/offline-read-panel';
import { CustomerShell } from '@/components/customer-shell';
import { CustomerAuth } from '@/components/booking/customer-auth';
import { Button } from '@/components/ui/button';
import { RequestState } from '@/components/ui/request-state';
import { Skeleton } from '@/components/ui/skeleton';
import { commandKey, RequestError, type Options } from '@/lib/api/client';
import { useLeaveGuard } from '@/components/provider/use-leave-guard';
import './money.css';
export type MoneyAPI={call:<T>(path:string,options?:Options & {fresh?:boolean})=>Promise<T>};
export const toman=(value:string|number)=>new Intl.NumberFormat('fa-IR').format(Number(value)/10)+' تومان';
export const digits=(v:string)=>v.replace(/[۰-۹]/g,c=>String(c.charCodeAt(0)-1776)).replace(/[٠-٩]/g,c=>String(c.charCodeAt(0)-1632));
export function rial(v:string){const n=Number(digits(v));if(!/^\d+$/.test(digits(v))||!Number.isSafeInteger(n)||n<0||n>1_000_000_000)throw new Error('مبلغ را به تومان و بدون اعشار وارد کن.');return String(n*10)}
export const states:Record<string,string>={created:'در صف بررسی',requesting:'آماده‌سازی پرداخت',ready:'آمادهٔ پرداخت',verifying:'در حال بررسی',paid:'پرداخت تأیید شد',pending:'در حال پردازش',submitting:'در حال ارسال',settled:'واریز شد',partial:'واریز بخشی؛ مانده بازگشت داده شد',failed:'ناموفق',expired:'مهلت ارسال تمام شد',review:'در حال پیگیری',review_required:'نیاز به پیگیری',verified:'تأیید شده',rejected:'نیاز به اصلاح',missing:'تکمیل نشده',draft:'پیش‌نویس',sending:'در حال ارسال',complete:'پایان ارسال',confirmed:'تأیید شده',cancelled:'لغو شده',completed:'انجام شده',in_progress:'در حال انجام',held:'در انتظار پرداخت'};
export function Status({value}:{value:string}){return <span className={'money-status money-status-'+value}>{states[value]??'در حال بررسی'}</span>}
export function useMoneyCommand(api:MoneyAPI){
 const [busy,setBusy]=useState(false),[error,setError]=useState<Error|null>(null),[unknown,setUnknown]=useState(false);const lock=useRef(false),pending=useRef<{path:string;options:Options}|null>(null);
 useLeaveGuard(busy||unknown,()=>lock.current||pending.current!==null);
 async function run<T>(path:string,body:unknown):Promise<T|undefined>{if(lock.current)return;if(pending.current&&pending.current.path!==path){setError(new Error('ابتدا نتیجهٔ درخواست قبلی را از همان دکمه بررسی کن.'));return}lock.current=true;setBusy(true);setError(null);const p=pending.current??{path,options:{method:'POST' as const,body,key:commandKey()}};pending.current=p;
 try{const out=await api.call<T>(p.path,p.options);pending.current=null;setUnknown(false);return out}catch(e){setError(e instanceof Error?e:new Error('درخواست انجام نشد.'));const uncertain=e instanceof RequestError&&(e.outcomeUnknown||e.code==='command.in_flight')||e instanceof Error&&e.name==='AbortError';setUnknown(uncertain);if(!uncertain)pending.current=null;return undefined}finally{lock.current=false;setBusy(false)}}
 async function retry<T>(){const request=pending.current;if(request)return run<T>(request.path,request.options.body)}
 return {run,retry,busy,error,unknown,setError};
}
export function CustomerGate({children,title='کیف پول من',renderOffline}:{children:(api:MoneyAPI)=>React.ReactNode;title?:string;renderOffline?:(retry:()=>void)=>React.ReactNode}){
 const {session,status,profile,suspended,error}=useSession('customer');useEffect(()=>{void session.ensure()},[session]);
 const offline=useOfflineRead(session);
 const preview=offline.unavailable&&status!=='anonymous';
 const retryOffline=()=>void session.resume();
 return <CustomerShell title={title}>{preview&&(renderOffline?renderOffline(retryOffline):<OfflineReadPanel page="/wallet/" realm="customer" values={offline.values} retry={retryOffline}/>)}<Activity mode={preview?'hidden':'visible'}><div className="money-customer"><RequestState error={error} retry={()=>void session.ensure(true)}/>{status==='unknown'||suspended?<Skeleton label="در حال بررسی حساب…"/>:null}{status==='anonymous'?<Activity mode={suspended?'hidden':'visible'}><section className="money-card"><h2>حساب مشتری</h2><CustomerAuth onReady={()=>void session.ensure(true)}/></section></Activity>:status==='authenticated'&&profile?<Activity key={'customer:'+profile.id} mode={suspended?'hidden':'visible'}>{children(session.api)}</Activity>:status!=='unknown'&&!suspended?<Button onClick={()=>void session.ensure(true)}>بررسی دوباره</Button>:null}</div></Activity></CustomerShell>;
}
export function MoneyInput({label,value,onChange,min='0',disabled=false,unit='تومان'}:{unit?:string;label:string;value:string;onChange:(v:string)=>void;min?:string;disabled?:boolean}){return <label className="money-field">{label}<span><input inputMode="numeric" dir="ltr" value={value} onChange={e=>onChange(digits(e.target.value).replace(/[^0-9]/g,''))} min={min} maxLength={10} disabled={disabled}/><small>{unit}</small></span></label>}
export function paymentLink(id:string,realm:string,launch=false){return '/payment/?realm='+realm+'&id='+encodeURIComponent(id)+(launch?'&start=1':'')}
