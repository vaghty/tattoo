'use client';
import { useState } from 'react';
import type { Offer, OfferPricing } from '@/lib/api/contract';
import type { ProviderContext } from '@/components/provider/shell';
import { ClientPicker } from '@/components/provider/client-picker';
import { Button } from '@/components/ui/button';
import { DatePicker } from '@/components/ui/date-picker';
import { TimePicker } from '@/components/ui/time-picker';
import { RequestState } from '@/components/ui/request-state';
import { dateKey, money, today } from '@/lib/format';
export function EligibilityPreview({ctx,offer}:{ctx:ProviderContext;offer:Offer}){
 const [client,setClient]=useState(''),[date,setDate]=useState(()=>dateKey(new Date(Date.now()+86400000))),[start,setStart]=useState('10:00'),[ids,setIDs]=useState<string[]>(offer.definition.service_ids.length?offer.definition.service_ids:ctx.workspace.document.services.filter(s=>!s.archived).slice(0,1).map(s=>s.id)),[pricing,setPricing]=useState<OfferPricing|null>(null),[error,setError]=useState<Error|null>(null),[busy,setBusy]=useState(false);
 async function preview(){setBusy(true);setError(null);setPricing(null);try{setPricing(await ctx.api.call<OfferPricing>('/v1/provider/offers/preview',{method:'POST',body:{client_id:client,quote:{service_ids:ids,date,start}}}))}catch(e){if(e instanceof Error&&e.name!=='AbortError')setError(e)}finally{setBusy(false)}}
 const match=pricing?.eligible_offers.find(o=>o.id===offer.id);
 return <details className="offer-preferences"><summary>بررسی شرایط برای مشتری</summary><form onSubmit={e=>{e.preventDefault();void preview()}}><fieldset className="offer-form-section" disabled={busy}><ClientPicker api={ctx.api} value={client} onChange={setClientID=>{setClient(setClientID);setPricing(null)}}/><p className="offer-help">برای شبیه‌سازی مشتری تازه، انتخاب مشتری را خالی بگذار. سوابق مشتری انتخاب‌شده از دفتر خودت خوانده می‌شود.</p><div className="offer-two-columns"><DatePicker label="روز نوبت نمونه" value={date} min={today()} onChange={setDate}/><TimePicker label="ساعت نوبت نمونه" value={start} onChange={setStart}/></div>{ctx.workspace.document.services.filter(s=>!s.archived).map(s=><label className="offer-check" key={s.id}><input type="checkbox" checked={ids.includes(s.id)} onChange={()=>setIDs(old=>old.includes(s.id)?old.filter(id=>id!==s.id):[...old,s.id])}/>{s.name}</label>)}</fieldset><Button variant="outline" disabled={busy||!ids.length} loading={busy}>بررسی شرایط و مبلغ</Button><RequestState error={error}/>{pricing?<p role="status">{match?'این انتخاب واجد شرایط است؛ تخفیف پیشنهاد: '+money(match.discount_rial):'این انتخاب فعلاً شرایط این پیشنهاد را ندارد.'} هیچ نوبتی ثبت نشده است.</p>:null}</form></details>
}
