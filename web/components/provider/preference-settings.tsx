"use client";
import { useEffect, useRef, useState } from 'react';
import type { SessionAPI } from '@/components/auth/session-provider';
import { RequestError, type Realm } from '@/lib/api/client';
import { csrf } from '@/lib/api/session-cookie';
import type { NotificationPreferences, NotificationPushPreferences } from '@/lib/api/contract';
import { preferenceDelta, preferenceSnapshot, pushCategories, validQuietHours } from '@/lib/notifications/preferences';

type Lifetime = { controller:AbortController; scope:string; token:string; realm:Realm; busy:boolean };
const labels: Record<keyof NotificationPushPreferences,string>={appointments:'نوبت‌ها',consultations:'مشاوره و درخواست‌ها',reviews:'نظرها و بازخوردها',reminders:'یادآوری‌ها',subscriptions:'اشتراک',digest:'خلاصهٔ اعلان‌ها'};

export function PreferenceSettings({api,realm}:{api:SessionAPI;realm:Realm}) {
  const lifetime=useRef<Lifetime|null>(null);
  const scope=api.commandScope(), token=csrf(realm);
  const [base,setBase]=useState<NotificationPreferences|null>(null);
  const [draft,setDraft]=useState<NotificationPreferences|null>(null);
  const [busy,setBusy]=useState(false);
  const [message,setMessage]=useState('');
  const [error,setError]=useState('');
  const path='/v1/'+realm+'/notification-preferences';
  // The token is only a same-session fence in transient memory; never render it,
  // persist it, or send an extra header. The realm-bound client authorizes calls.
  const valid=(ctx:Lifetime)=>lifetime.current===ctx&&!ctx.controller.signal.aborted&&!!ctx.scope&&ctx.realm===realm&&ctx.scope===api.commandScope()&&ctx.token===csrf(realm);
  const current=!!lifetime.current&&valid(lifetime.current);
  function snapshot(value:unknown) {
    const result=preferenceSnapshot(value);
    // The backend forbids enabling subscription preferences for customers.
    if(realm==='customer'&&result.push.subscriptions)throw new Error('Unsupported customer subscription preference');
    return result;
  }
  async function load(ctx:Lifetime) {
    if(!valid(ctx))return;
    setBase(null);setDraft(null);
    const value=snapshot(await api.call<NotificationPreferences>(path,{fresh:true,signal:ctx.controller.signal}));
    if(valid(ctx)){setBase(value);setDraft(value)}
  }
  async function run(ctx:Lifetime, action:()=>Promise<void>) {
    if(!valid(ctx)||ctx.busy)return;
    ctx.busy=true;setBusy(true);setError('');
    try{await action()}catch{if(valid(ctx))setError('دریافت یا تأیید تنظیمات ممکن نشد. دوباره وضعیت را بررسی کن.')}
    finally{if(valid(ctx)){ctx.busy=false;setBusy(false)}}
  }
  useEffect(()=>{
    const ctx:Lifetime={controller:new AbortController(),scope,token,realm,busy:false}; lifetime.current=ctx;
    setBase(null);setDraft(null);setMessage('');setError('');setBusy(false);
    void run(ctx,()=>load(ctx));
    return ()=>{ctx.controller.abort();if(lifetime.current===ctx)lifetime.current=null};
  },[api,realm,scope,token]);
  const patch=current&&base&&draft?preferenceDelta(base,draft):null;
  const validHours=!!draft&&validQuietHours(draft.quiet_hours.start,draft.quiet_hours.end);
  const save=()=>{
    const ctx=lifetime.current;
    if(!ctx||!valid(ctx)){setBase(null);setDraft(null);setBusy(false);return}
    if(!base||!draft||!patch||!validHours||(realm==='customer'&&patch.push?.subscriptions!==undefined))return;
    const intent=draft,version=base.version;
    void run(ctx,async()=>{
      setMessage('');
      try{
        const value=snapshot(await api.call<NotificationPreferences>(path,{method:'PATCH',version,body:patch,signal:ctx.controller.signal}));
        if(!valid(ctx))return;
        if(value.version<=version||preferenceDelta(value,intent))throw new Error('Unconfirmed preference update');
        setBase(value);setDraft(value);setMessage('ترجیحات حساب ذخیره شد. اعمال آن‌ها هنوز کامل نیست.');
      }catch(e){
        if(!valid(ctx))return;
        if(e instanceof RequestError&&e.status===400){setError('تنظیمات پذیرفته نشد. گزینه‌ها و ساعت‌ها را بررسی کن.');return}
        setMessage(e instanceof RequestError&&e.status===412?'تنظیمات در جای دیگری تغییر کرده است. تغییرات تو ذخیره نشد؛ نسخهٔ تازه را دوباره بررسی کن.':'نتیجهٔ ذخیره تأیید نشد. وضعیت تازه را بررسی کن.');
        // Refresh is read-only. Never replay a stale or uncertain PATCH.
        await load(ctx);
      }
    });
  };
  const refresh=()=>{
    const ctx=lifetime.current;if(!ctx||!valid(ctx))return;
    void run(ctx,()=>load(ctx));
  };
  return <section className="push-settings preference-settings" aria-labelledby="preference-settings-title">
    <h3 id="preference-settings-title">ترجیحات اعلان حساب</h3>
    <p>این انتخاب‌ها برای حساب {realm==='provider'?'ارائه‌دهنده':'مشتری'} ذخیره می‌شوند. اعمال ترجیحات هنوز کامل نیست. تنظیم نوبت‌ها، نظرها و ساعات آرام فعلاً فقط می‌تواند ارسال اختیاری به دستگاه دربارهٔ {realm==='provider'?'شروع انجام نوبت، نظر تازه و پاسخ به نظر':'شروع انجام نوبت، پایان انجام نوبت و پاسخ به نظر'} را محدود کند. سایر گزینه‌ها فعلاً فقط ذخیره می‌شوند. پیام‌های ضروری و امنیتی، پیامک و صندوق اعلان‌ها تغییر نمی‌کنند.</p>
    {current&&draft&&base?<form onSubmit={event=>{event.preventDefault();save()}}>
      <fieldset disabled={busy}><legend>انواع اعلان اختیاری دستگاه</legend>
        {pushCategories.filter(key=>realm==='provider'||key!=='subscriptions').map(key=><label key={key} className="preference-option"><input type="checkbox" checked={draft.push[key]} onChange={event=>{const checked=event.currentTarget.checked;setDraft(prev=>prev?{...prev,push:{...prev.push,[key]:checked}}:prev);setMessage('');setError('')}}/>{labels[key]}</label>)}
      </fieldset>
      <fieldset disabled={busy}><legend>ترجیحات ساعات آرام (به وقت تهران)</legend>
        <label className="preference-option"><input type="checkbox" checked={draft.quiet_hours.enabled} onChange={event=>{const enabled=event.currentTarget.checked;setDraft(prev=>prev?{...prev,quiet_hours:{...prev.quiet_hours,enabled}}:prev);setMessage('');setError('')}}/>ساعات آرام</label>
        {(['start','end'] as const).map(key=><label key={key} className="preference-time">{key==='start'?'از ساعت':'تا ساعت'}<input dir="ltr" type="time" required value={draft.quiet_hours[key]} onChange={event=>{const value=event.currentTarget.value;setDraft(prev=>prev?{...prev,quiet_hours:{...prev.quiet_hours,[key]:value}}:prev);setMessage('');setError('')}}/></label>)}
        {!validHours?<p role="alert">ساعت شروع و پایان باید معتبر و متفاوت باشند.</p>:null}
      </fieldset>
      <div className="push-settings-actions"><button type="submit" disabled={busy||!patch||!validHours}>ذخیرهٔ ترجیحات حساب</button></div>
    </form>:current&&!busy?<div className="push-settings-actions"><button type="button" onClick={refresh}>بررسی دوبارهٔ ترجیحات حساب</button></div>:null}
    {!current&&lifetime.current?<p role="status">نشست حساب تغییر کرده است. صندوق اعلان‌ها را ببند و دوباره باز کن.</p>:busy||!current?<p role="status">در حال دریافت یا بررسی تنظیمات حساب…</p>:null}
    {current&&message?<p role="status">{message}</p>:null}{current&&error?<p role="alert">{error}</p>:null}
  </section>;
}
