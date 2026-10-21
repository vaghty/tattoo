'use client';
import { useEffect, useRef, useState } from 'react';
import { Gift } from 'lucide-react';
import type { OfferCard, OfferCards, OfferCustomerArea, OfferPriceLine, ShopService } from '@/lib/api/contract';
import { createClient, commandKey, RequestError } from '@/lib/api/client';
import { authClient, csrf } from '@/lib/api/auth';
import { Button } from '@/components/ui/button';
import { OfferDetails, OfferTile, discountLabel } from './shared';
import './offers.css';

export type OfferPrices=Record<string,OfferPriceLine>;
export function BusinessOffers({username,services,onPrices}:{username:string;services:ShopService[];onPrices:(prices:OfferPrices)=>void}){
 const publicAPI=useRef(createClient()),customer=useRef(authClient('customer')),[cards,setCards]=useState<OfferCard[]>([]),[selected,setSelected]=useState<OfferCard|null>(null),[now,setNow]=useState(Date.now()),[failed,setFailed]=useState(false);
 const priceKey=useRef('');
 useEffect(()=>{const prices:OfferPrices={};for(const o of cards){if(!['available','earned'].includes(o.status)||o.expires_at&&Date.parse(o.expires_at)<=now||!o.visibility.services)continue;for(const price of o.service_prices??[]){if(!prices[price.service_id]||BigInt(price.final_rial)<BigInt(prices[price.service_id].final_rial))prices[price.service_id]=price}}const key=JSON.stringify(prices);if(key!==priceKey.current){priceKey.current=key;onPrices(prices)}},[cards,now,onPrices]);
 useEffect(()=>{
  const a=publicAPI.current,c=customer.current;let live=true,epoch=0,controller:AbortController|null=null,publicCards:OfferCard[]=[],personalCards:OfferCard[]=[];
  const merge=()=>{const byID=new Map(publicCards.map(o=>[o.id,o]));personalCards.forEach(o=>byID.set(o.id,o));setCards([...byID.values()])};
  const refresh=()=>{controller?.abort();const own=++epoch,read=new AbortController();controller=read;setSelected(null);setCards(publicCards);onPrices({});if(document.visibilityState==='hidden')return;
   personalCards=[];const tasks=[a.request<OfferCards>('/v1/public/businesses/'+encodeURIComponent(username)+'/offers',{signal:read.signal}).then(v=>{if(live&&own===epoch&&!read.signal.aborted){publicCards=v.items??[];merge();setFailed(false)}}).catch(e=>{if(live&&own===epoch&&!read.signal.aborted&&e instanceof Error&&e.name!=='AbortError'){publicCards=[];merge();setFailed(true)}})];
   if(csrf('customer'))tasks.push(c.call<OfferCustomerArea>('/v1/customer/offers?'+new URLSearchParams({business:username}),{signal:read.signal}).then(v=>{if(live&&own===epoch&&!read.signal.aborted){personalCards=(v.items??[]).filter(o=>['available','earned','locked'].includes(o.status)&&o.visibility.profile);merge();const prices:OfferPrices={};for(const o of personalCards){if(o.visibility.services)for(const price of o.service_prices??[]){if(!prices[price.service_id]||BigInt(price.final_rial)<BigInt(prices[price.service_id].final_rial))prices[price.service_id]=price}}onPrices(prices)}}).catch(e=>{if(e instanceof RequestError&&e.status===401)return}));
   // Public and personalized reads are independent; apply their merged result
   // after both settle so a late public response cannot erase private offers.
   void Promise.allSettled(tasks).then(()=>{if(live&&own===epoch&&!read.signal.aborted)setNow(Date.now())});
  };
  const changed=(e:Event)=>{if((e as CustomEvent<{realm?:string}>).detail?.realm==='customer')refresh()};const channel='BroadcastChannel' in window?new BroadcastChannel('barbers-session'):null;if(channel)channel.onmessage=e=>{if(e.data?.realm==='customer')refresh()};
  const timer=setInterval(()=>{if(!document.hidden)refresh()},30000),clock=setInterval(()=>setNow(Date.now()),1000);window.addEventListener('focus',refresh);document.addEventListener('visibilitychange',refresh);window.addEventListener('barbers-session',changed);refresh();
  return()=>{live=false;controller?.abort();channel?.close();clearInterval(timer);clearInterval(clock);window.removeEventListener('focus',refresh);document.removeEventListener('visibilitychange',refresh);window.removeEventListener('barbers-session',changed);a.dispose();c.dispose()}
 },[username,onPrices]);
 const active=cards.filter(o=>(!o.expires_at||Date.parse(o.expires_at)>now)&&['available','earned'].includes(o.status));active.sort((a,b)=>Number(b.private)-Number(a.private)||Number(b.visibility.featured)-Number(a.visibility.featured)||a.id.localeCompare(b.id));const primary=active.find(o=>o.visibility.badge)||active[0];
 function details(offer:OfferCard){setSelected(offer);if(csrf('customer'))void customer.current.call('/v1/customer/offers/'+offer.id+'/view',{method:'POST',key:commandKey()}).catch(()=>{})}
 if(!primary)return failed?<p className="offer-help">پیشنهادهای مجموعه موقتاً در دسترس نیستند.</p>:null;
 return <section className="business-offers" aria-label="پیشنهادهای مجموعه">{primary.visibility.badge?<button className="business-offer-badge" onClick={()=>details(primary)}><Gift size={15}/>{primary.visibility.badge_text||discountLabel(primary.discount)}</button>:null}<div className="business-featured-offer"><span className="offer-symbol"><Gift size={24}/></span><div><h2>{primary.private?'پیشنهاد ویژه برای شما':primary.name}</h2><p>{primary.private?primary.name:primary.message||primary.description}</p></div><Button variant="outline" onClick={()=>details(primary)}>مشاهده پیشنهاد</Button></div>{active.length>1?<details><summary>{active.length.toLocaleString('fa-IR')} پیشنهاد موجود</summary><div className="offers-grid">{active.map(o=><OfferTile key={o.id} offer={o} onDetails={details}/>)}</div></details>:null}<OfferDetails offer={selected&&(!selected.expires_at||Date.parse(selected.expires_at)>now)?selected:null} services={services} onClose={()=>setSelected(null)}/></section>
}
