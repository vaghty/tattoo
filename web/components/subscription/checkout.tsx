"use client";
import {useEffect,useState} from 'react';
import type {SessionAPI} from '@/components/auth/session-provider';
import {Button} from '@/components/ui/button';
import {RequestState} from '@/components/ui/request-state';
import {useMoneyCommand} from '@/components/money/shared';
import {money} from '@/lib/money-format';
type Offer={id:string;paid_months:number;price_rial:string};
export function SubscriptionCheckout({api}:{api:SessionAPI}){
 const [offers,setOffers]=useState<Offer[]>([]),[error,setError]=useState<Error|null>(null);
 const cmd=useMoneyCommand(api);
 useEffect(()=>{let live=true;void api.call<{items:Offer[]}>('/v1/provider/subscription/offers').then(r=>{if(live)setOffers(r.items)}).catch(e=>{if(live)setError(e)});return()=>{live=false}},[api]);
 return <section className="subscription-checkout" aria-labelledby="subscription-checkout-title"><h2 id="subscription-checkout-title">خرید یا تمدید اشتراک پایه</h2><p>دوره‌ها بر اساس ماه تقویم شمسی محاسبه می‌شوند. تمدید زودهنگام به انتهای دورهٔ فعلی اضافه می‌شود. تمدید خودکار و برداشت دوره‌ای نداریم.</p><RequestState error={error||cmd.error}/><div className="subscription-offers">{offers.map(o=><article key={o.id} className="subscription-card"><h3>{o.paid_months.toLocaleString('fa-IR')} ماه پایه</h3><strong>{money(o.price_rial)}</strong><Button disabled={cmd.busy} onClick={()=>void cmd.run<{payment_id:string}>('/v1/provider/subscription/purchase',{offer_id:o.id}).then(r=>{if(r)window.location.assign('/payment/?realm=provider&start=1&id='+encodeURIComponent(r.payment_id))})}>{cmd.busy?'در حال آماده‌سازی…':'انتخاب و پرداخت'}</Button></article>)}</div></section>
}
