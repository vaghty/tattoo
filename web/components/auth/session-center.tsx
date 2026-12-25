"use client";
import {useEffect,useRef,useState} from 'react';
import {Button} from '@/components/ui/button';
import {Dialog,DialogContent,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {RequestError,commandKey,type Realm} from '@/lib/api/client';
import type {SessionDevice,SessionDevicePage,SessionRevokeOthersResult} from '@/lib/api/contract';
import {csrf} from '@/lib/api/session-cookie';
import {validSessionName,sessionPage,sessionDevice,mergeSessionPages,sessionRoster,sessionName} from '@/lib/session-devices';
import type {SessionAPI} from './session-provider';

type Owner={scope:string;csrf:string};
type Lifetime={owner:Owner;realm:Realm;controller:AbortController};
type Pending={kind:'rename';device:SessionDevice;name:string}|{kind:'remove';device:SessionDevice}|{kind:'others';key:string;roster:string};
type Confirmation={kind:'rename';device:SessionDevice}|{kind:'remove';device:SessionDevice}|{kind:'others';key?:string};
const same=(a:Owner,b:Owner)=>a.scope===b.scope&&a.csrf===b.csrf;
const ownerOf=(api:SessionAPI,realm:Realm):Owner=>({scope:api.commandScope(),csrf:csrf(realm)});
const sessionPath=(realm:Realm)=>'/v1/'+realm+'/auth/sessions';
const fnum=(value:number)=>value.toLocaleString('fa-IR');
function date(value:string|null){if(!value)return 'ثبت نشده';return new Intl.DateTimeFormat('fa-IR',{dateStyle:'medium',timeZone:'Asia/Tehran'}).format(new Date(value))}
function messageFor(error:unknown){
  if(error instanceof RequestError){
    if(error.code==='auth.reauthentication_required')return 'برای خروج از نشست‌های دیگر، ابتدا با ورود دوباره و رمز یک‌بارمصرف هویت خود را تأیید کنید. اینجا پیامکی ارسال نمی‌شود.';
    if(error.status===412)return 'اطلاعات نشست تغییر کرده است. فهرست تازه را بررسی کنید و در صورت نیاز دوباره تصمیم بگیرید.';
    if(error.status===404)return 'این نشست دیگر در دسترس نیست. فهرست را بررسی کنید.';
    if(error.code==='network.offline')return 'اتصال برقرار نیست؛ درخواست ارسال نشد.';
    if(error.status===429)return 'درخواست‌های زیادی ثبت شده است. کمی بعد وضعیت نشست‌ها را بررسی کنید.';
  }
  return 'درخواست انجام نشد. فهرست نشست‌ها را دوباره بررسی کنید.';
}

export function SessionCenter({api,realm}:{api:SessionAPI;realm:Realm}) {
  const owner=ownerOf(api,realm);
  const lifetime=useRef<Lifetime|null>(null), lock=useRef(false);
  const [page,setPage]=useState<{owner:Owner;realm:Realm;value:SessionDevicePage}|null>(null);
  const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('');
  const [confirmation,setConfirmation]=useState<Confirmation|null>(null),[name,setName]=useState('');
  const [uncertain,setUncertain]=useState<Pending|null>(null);
  const [reconciled,setReconciled]=useState(false);
  const owns=(ctx:Lifetime)=>lifetime.current===ctx&&!ctx.controller.signal.aborted&&!document.hidden&&ctx.realm===realm&&same(ctx.owner,owner)&&same(ctx.owner,ownerOf(api,realm));
  const check=(ctx:Lifetime)=>{if(!owns(ctx))throw new DOMException('Session changed','AbortError')};
  const owned=lifetime.current!==null&&owns(lifetime.current);
  const currentPage=owned&&page?.realm===realm&&same(page.owner,owner)?page.value:null;
  const items=currentPage?.items??[], complete=!!currentPage&&!currentPage.next_cursor&&items.filter(v=>v.current).length===1;
  const others=items.filter(v=>!v.current);
  const path=sessionPath(realm);

  async function get(ctx:Lifetime,before=''):Promise<SessionDevicePage>{
    check(ctx);
    const raw=await api.call<SessionDevicePage>(path+(before?'?before='+encodeURIComponent(before):''),{fresh:true,signal:ctx.controller.signal});
    check(ctx);return sessionPage(raw,before);
  }
  function store(ctx:Lifetime,value:SessionDevicePage){
    check(ctx);setPage({owner:ctx.owner,realm,value});
  }
  function reconcile(ctx:Lifetime,value:SessionDevicePage,pending:Pending|null){
    if(!pending)return;
    check(ctx);
    const target=pending.kind==='others'?null:value.items.find(v=>v.id===pending.device.id);
    // Absence is meaningful only on a complete roster. Never assert a command
    // caused this observed state; a session could have expired independently.
    const all=!value.next_cursor&&value.items.filter(v=>v.current).length===1;
    if(pending.kind==='rename'&&target?.name===pending.name){
      setUncertain(null);setNotice('نام در فهرست تازه ثبت شده است.');setError('');
    }else if(pending.kind==='remove'&&all&&!target){
      setUncertain(null);setNotice('این نشست دیگر در فهرست نشست‌های فعال نیست.');setError('');
    }else if(pending.kind==='others'&&all&&!value.items.some(v=>!v.current)){
      setUncertain(null);setNotice('در فهرست تازه نشست فعال دیگری دیده نشد.');setError('');
    }else {
      setReconciled(all||!!target);setError('نتیجهٔ درخواست قبلی قطعی نیست. فهرست تازه را بررسی کنید؛ هیچ دستوری خودکار تکرار نمی‌شود.');
    }
  }
  async function load(ctx:Lifetime,pending:Pending|null=null,before='',previous?:SessionDevicePage){
    if(!before){setPage(null);setReconciled(false)}
    const next=await get(ctx,before);
    const value=previous?mergeSessionPages(previous,next):next;
    store(ctx,value);reconcile(ctx,value,pending);return value;
  }
  useEffect(()=>{
    const ctx:Lifetime={owner,realm,controller:new AbortController()};
    lifetime.current=ctx;lock.current=false;
    setPage(null);setError('');setNotice('');setConfirmation(null);setUncertain(null);setReconciled(false);setName('');setBusy(false);
    if(!owner.scope||!owner.csrf||document.hidden)return()=>ctx.controller.abort();
    lock.current=true;setBusy(true);
    void load(ctx).catch(()=>{if(owns(ctx))setError('فهرست نشست‌ها دریافت نشد. اتصال را بررسی کنید.')}).finally(()=>{if(lifetime.current===ctx){lock.current=false;setBusy(false)}});
    return()=>{ctx.controller.abort()};
    // Profile and CSRF changes establish a new realm lifetime.
  },[api,realm,owner.scope,owner.csrf]);
  async function run(action:(ctx:Lifetime)=>Promise<void>){
    const ctx=lifetime.current;
    if(!ctx||lock.current||!owns(ctx)||!owner.scope||!owner.csrf)return;
    lock.current=true;setBusy(true);setError('');setNotice('');
    try{await action(ctx)}catch(e){if(owns(ctx))setError(messageFor(e))}
    finally{if(lifetime.current===ctx){lock.current=false;setBusy(false)}}
  }
  const open=(value:Confirmation)=>{
    if(!owned||busy||lock.current||!currentPage||uncertain)return;
    setConfirmation(value);setName(value.kind==='rename'?value.device.name:'');
  };
  async function refresh(pending=uncertain){await run(async ctx=>{await load(ctx,pending)})}
  async function more(){if(!currentPage?.next_cursor)return;await run(async ctx=>{await load(ctx,uncertain,currentPage.next_cursor,currentPage)})}
  function submit(){
    if(!confirmation||!currentPage||!owned||lock.current)return;
    const c=confirmation;
    const target=c.kind==='others'?null:items.find(v=>v.id===c.device.id);
    if(c.kind==='rename'&&(!target||target.version!==c.device.version||!validSessionName(name)||name.trim()===target.name))return;
    if(c.kind==='remove'&&(!target||target.current))return;
    if(c.kind==='others'&&(!complete||!others.length))return;
    const pending:Pending=c.kind==='rename'?{kind:'rename',name:name.trim(),device:c.device}:c.kind==='remove'?{kind:'remove',device:c.device}:
      {kind:'others',key:c.key??commandKey(),roster:sessionRoster(currentPage)};
    void run(async ctx=>{
      let succeeded=false;
      try{
        check(ctx);
        if(pending.kind==='rename'){
          const row=await api.call<SessionDevice>(path+'/'+encodeURIComponent(pending.device.id),{method:'PATCH',version:pending.device.version,body:{name:pending.name},signal:ctx.controller.signal});
          check(ctx);
          const verified=sessionDevice(row);
          if(verified.id!==pending.device.id||verified.name!==pending.name||verified.version<=pending.device.version)throw new Error('Uncertain rename response');
          setNotice('نام نشست ذخیره شد.');
        }else if(pending.kind==='remove'){
          await api.call<void>(path+'/'+encodeURIComponent(pending.device.id),{method:'DELETE',signal:ctx.controller.signal});
          check(ctx);setNotice('خروج از نشست دیگر تأیید شد.');
        }else{
          const result=await api.call<SessionRevokeOthersResult>(path+'/revoke-others',{method:'POST',body:{},key:pending.key,signal:ctx.controller.signal});
          check(ctx);if(!Number.isSafeInteger(result?.revoked_count)||result.revoked_count<0)throw new Error('Uncertain revoke result');
          setNotice(result.revoked_count? `خروج از ${fnum(result.revoked_count)} نشست دیگر تأیید شد.`:'نشست فعال دیگری برای خروج وجود نداشت.');
        }
        succeeded=true;setUncertain(null);setReconciled(false);
        window.dispatchEvent(new Event('barbers-notifications-refresh'));
      }catch(e){
        if(!owns(ctx))return;
        const ambiguous=!(e instanceof RequestError)||e.outcomeUnknown||e.code==='command.in_flight';
        if(ambiguous){setUncertain(pending);setReconciled(false);setError('نتیجهٔ درخواست مشخص نیست. ابتدا فهرست نشست‌ها را دوباره بررسی کنید.');setPage(null)}
        else{
          setUncertain(null);setReconciled(false);setError(messageFor(e));
          // A definitive failure does not silently replay a mutation. Require a
          // fresh roster for conflict/missing data before another decision.
          if(e.status===412||e.status===404)setPage(null);
        }
      }finally{if(owns(ctx)){setConfirmation(null);setName('')}}
      if(succeeded){
        try{await load(ctx)}catch{if(owns(ctx))setError('درخواست تأیید شد، اما فهرست تازه دریافت نشد. دوباره بررسی کنید.')}
      }
    });
  }
  // An ambiguous bulk command is reissued only on an explicit confirmation,
  // with the same key and the same complete observed roster. A changed roster
  // observed before retry requires a fresh decision. If uncommitted, a replay
  // can still affect later logins; confirmation describes this explicitly.
  const retryBulk=uncertain?.kind==='others'&&reconciled&&complete&&others.length>0&&sessionRoster(currentPage!)===uncertain.roster;
  const allowFreshDecision=!!uncertain&&reconciled&&complete;
  return <section className="session-center" aria-label="مدیریت نشست‌های حساب" aria-busy={owned&&busy}>
    <p className="session-center-intro">نشست‌های فعال حساب {realm==='provider'?'ارائه‌دهنده':'مشتری'} را بررسی کن. خروج از یک نشست با غیرفعال‌کردن اعلان آن فرق دارد؛ اعلان این دستگاه را جداگانه در بخش اعلان‌ها مدیریت کن. تاریخ‌ها به وقت تهران نمایش داده می‌شوند.</p>
    {!owned||!currentPage?<div className="session-center-controls"><Button size="sm" type="button" variant="outline" disabled={!owned||busy} onClick={()=>void refresh()}>بررسی فهرست نشست‌ها</Button></div>:null}
    {owned&&busy?<p role="status">در حال بررسی نشست‌ها…</p>:null}
    {owned&&notice?<p role="status">{notice}</p>:null}
    {owned&&error?<p role="alert">{error}</p>:null}
    {owned&&currentPage?<>
      <div className="session-center-list-heading"><p>{complete?`${fnum(items.length)} نشست فعال`:`${fnum(items.length)} نشست نمایش داده شده`}</p><Button size="sm" variant="ghost" type="button" disabled={busy} onClick={()=>void refresh()}>به‌روزرسانی</Button></div>
      <ul className="session-center-list">{items.map(row=><li key={row.id}>
        <div className="session-center-title"><h3><bdi>{sessionName(row)}</bdi></h3>{row.current?<span className="session-center-current">این دستگاه</span>:null}</div>
        <dl><div><dt>ورود</dt><dd><time dateTime={row.created_at}>{date(row.created_at)}</time></dd></div><div><dt>آخرین تأیید ورود</dt><dd>{row.last_authenticated_at?<time dateTime={row.last_authenticated_at}>{date(row.last_authenticated_at)}</time>:'ثبت نشده'}</dd></div><div><dt>اعتبار تا</dt><dd><time dateTime={row.expires_at}>{date(row.expires_at)}</time></dd></div><div><dt>اعلان دستگاه</dt><dd>{row.push_registered?'ثبت شده':'ثبت نشده'}</dd></div></dl>
        <div className="session-center-controls"><Button size="sm" variant="outline" type="button" disabled={busy||!!uncertain} onClick={()=>open({kind:'rename',device:row})}>ویرایش نام</Button>
        {!row.current?<Button size="sm" variant="outline" className="session-center-danger" type="button" disabled={busy||!!uncertain} onClick={()=>open({kind:'remove',device:row})}>خروج از دستگاه</Button>:null}</div>
      </li>)}</ul>
      {currentPage.next_cursor?<Button variant="outline" type="button" disabled={busy} onClick={()=>void more()}>نشست‌های بیشتر</Button>:null}
      {!complete?<p>برای خروج از همهٔ نشست‌های دیگر، ابتدا فهرست کامل را دریافت کن.</p>:null}
      {retryBulk?<Button type="button" variant="outline" disabled={busy} onClick={()=>setConfirmation({kind:'others',key:uncertain!.kind==='others'?uncertain!.key:undefined})}>پیگیری همان درخواست قبلی</Button>:null}
      {allowFreshDecision?<Button type="button" variant="ghost" disabled={busy} onClick={()=>{setUncertain(null);setReconciled(false);setNotice('فهرست تازه دریافت شد؛ برای هر تغییر دوباره تأیید لازم است.');setError('')}}>بررسی شد؛ تصمیم تازه می‌گیرم</Button>:null}
      <Button variant="outline" type="button" className="session-center-danger" disabled={busy||!complete||!others.length||!!uncertain} onClick={()=>open({kind:'others'})}>خروج از همهٔ نشست‌های دیگر</Button>
    </>:null}
    <Dialog open={owned&&!!confirmation} onOpenChange={value=>{if(!value&&!lock.current){setConfirmation(null);setName('')}}}>
      {owned&&confirmation?<DialogContent allowBackdropClose={!busy} onEscapeKeyDown={event=>{if(lock.current)event.preventDefault()}}>
        <DialogTitle>{confirmation.kind==='rename'?'ویرایش نام نشست':confirmation.kind==='remove'?'خروج از دستگاه':confirmation.key?'پیگیری درخواست قبلی':'خروج از نشست‌های دیگر'}</DialogTitle>
        <DialogDescription>{confirmation.kind==='rename'?'این نام برای تشخیص نشست در فهرست حساب است.':confirmation.kind==='remove'?'این نشست از حساب خارج می‌شود. نشست فعلی و حساب دیگر دست‌نخورده می‌مانند.':confirmation.key?'همان دستور قبلی با شناسهٔ قبلی بررسی می‌شود؛ اگر هنوز انجام نشده باشد، همهٔ نشست‌های فعال دیگر در همان لحظه (حتی نشست جدید) خارج می‌شوند.':'تمام نشست‌های فعال دیگر این حساب (حتی نشست جدید در لحظهٔ درخواست) خارج می‌شوند. ورود اخیر با رمز یک‌بارمصرف لازم است؛ اینجا هیچ پیامکی خودکار ارسال نمی‌شود.'}</DialogDescription>
        {confirmation.kind==='rename'?<form className="session-center-confirm" onSubmit={event=>{event.preventDefault();submit()}}>
          <label>نام نشست<input value={name} onChange={event=>setName(event.target.value)} maxLength={128} disabled={busy} autoComplete="off" /></label>
          {!validSessionName(name)&&name.trim()!==''?<p>نام باید بین ۱ تا ۶۴ نویسهٔ معتبر باشد.</p>:null}
          <div className="session-center-controls"><Button type="submit" disabled={busy||!validSessionName(name)||name.trim()===confirmation.device.name}>ذخیره نام نشست</Button><Button variant="outline" type="button" disabled={busy} onClick={()=>{setConfirmation(null);setName('')}}>انصراف</Button></div>
        </form>:<div className="session-center-confirm">
          {confirmation.kind==='remove'?<p><bdi>{sessionName(confirmation.device)}</bdi></p>:<p>در فهرست تازه: {fnum(others.length)} نشست دیگر. این دستگاه باقی می‌ماند.</p>}
          <div className="session-center-controls"><Button type="button" className="session-center-danger-solid" disabled={busy} onClick={submit}>{confirmation.kind==='remove'?'تأیید خروج از دستگاه':confirmation.key?'تأیید پیگیری همان درخواست':'تأیید خروج از سایر نشست‌ها'}</Button><Button variant="outline" type="button" disabled={busy} onClick={()=>setConfirmation(null)}>انصراف</Button></div>
        </div>}
      </DialogContent>:null}
    </Dialog>
  </section>;
}
