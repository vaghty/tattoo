import { normalizeReferral, stableProOfferID, opaqueResourceID } from './checkout-links.ts';

/** Durable logical attempt, independent of the current catalogue. */
export type SubscriptionPurchaseBody = {
  offer_id: string;
  offer_revision?: string;
  expected_price_rial?: string;
  invite_code?: string;
  referral_code?: string;
};
export type PendingSubscriptionPurchase = {
  key: string;
  actor_id?: string;
  body: SubscriptionPurchaseBody;
  possiblyCommitted: boolean;
  snapshot?: { price_rial: string; paid_months: number };
};
type PendingState = { state:'empty' } | {state:'invalid'} | {state:'pending'; attempt:PendingSubscriptionPurchase};
type StorageLike=Pick<Storage,'getItem'|'setItem'|'removeItem'>;
const obj=(v:unknown):v is Record<string,unknown>=>typeof v==='object'&&v!==null&&!Array.isArray(v);
const validRial=(v:unknown):v is string=>typeof v==='string'&&/^[1-9][0-9]{0,10}$/.test(v)&&BigInt(v)<=10_000_000_000n&&BigInt(v)%10n===0n;

export function parsePendingSubscription(raw:string|null):PendingState {
 if(raw===null)return{state:'empty'};
 try {
  const saved:unknown=JSON.parse(raw);
  if(!obj(saved)||typeof saved.key!=='string'||!/^[\w-]{8,128}$/.test(saved.key)||!obj(saved.body))return{state:'invalid'};
  if(Object.keys(saved).some(k=>!['key','actor_id','body','possiblyCommitted','snapshot'].includes(k)))return{state:'invalid'};
  if(saved.actor_id!==undefined&&(typeof saved.actor_id!=='string'||!/^[A-Za-z][A-Za-z0-9_-]{1,100}$/.test(saved.actor_id)))return{state:'invalid'};
  const b=saved.body;
  if(Object.keys(b).some(k=>!['offer_id','offer_revision','expected_price_rial','invite_code','referral_code'].includes(k))||!(stableProOfferID(b.offer_id)))return{state:'invalid'};
  const dynamic=b.offer_revision!==undefined||b.expected_price_rial!==undefined;
  if(dynamic&&(typeof b.offer_revision!=='string'||!/^[a-z0-9][a-z0-9_-]{0,127}$/.test(b.offer_revision)||!validRial(b.expected_price_rial)))return{state:'invalid'};
  for(const field of ['invite_code','referral_code'] as const){const v=b[field];if(v!==undefined&&(typeof v!=='string'||normalizeReferral(v)!==v||!v))return{state:'invalid'};}
  if(b.invite_code!==undefined&&b.referral_code!==undefined)return{state:'invalid'};
  if(saved.possiblyCommitted!==undefined&&saved.possiblyCommitted!==true)return{state:'invalid'};
  let snapshot:PendingSubscriptionPurchase['snapshot'];
  if(saved.snapshot!==undefined){
   const v=saved.snapshot;
   if(!obj(v)||Object.keys(v).sort().join(',')!=='paid_months,price_rial'||!validRial(v.price_rial)||typeof v.paid_months!=='number'||!Number.isInteger(v.paid_months)||v.paid_months<1||v.paid_months>24)return{state:'invalid'};
   if(dynamic&&v.price_rial!==b.expected_price_rial)return{state:'invalid'};
   snapshot={price_rial:v.price_rial,paid_months:v.paid_months};
  }
  // Old records had no flags: outcome may already have committed.
  const body:SubscriptionPurchaseBody={offer_id:b.offer_id,...(dynamic?{offer_revision:b.offer_revision as string,expected_price_rial:b.expected_price_rial as string}:{}),...(b.invite_code!==undefined?{invite_code:b.invite_code as string}:b.referral_code!==undefined?{referral_code:b.referral_code as string}:{})};
  return{state:'pending',attempt:{key:saved.key,...(saved.actor_id?{actor_id:saved.actor_id}:{}),body,possiblyCommitted:true,...(snapshot?{snapshot}:{})}};
 }catch{return{state:'invalid'};}
}
export function readPendingSubscription(storage:StorageLike,key:string):PendingState {
 try{return parsePendingSubscription(storage.getItem(key));}catch{return{state:'invalid'};}
}
export function persistPendingSubscription(storage:StorageLike,key:string,attempt:PendingSubscriptionPurchase):void{
 const raw=JSON.stringify(attempt),parsed=parsePendingSubscription(raw);
 if(parsed.state!=='pending')throw new Error('اطلاعات سفارش معتبر نیست.');
 storage.setItem(key,raw);
 if(storage.getItem(key)!==raw)throw new Error('نگهداری امن شناسهٔ سفارش ممکن نیست.');
}
export function clearPendingSubscription(storage:StorageLike,key:string,attempt:PendingSubscriptionPurchase):void{
 const current=readPendingSubscription(storage,key);
 if(current.state!=='pending'||!samePendingSubscription(current.attempt,attempt))throw new Error('شناسهٔ سفارش پیشین تغییر کرده است.');
 storage.removeItem(key);
 if(storage.getItem(key)!==null)throw new Error('پاک کردن شناسهٔ سفارش تأیید نشد.');
}

export function samePendingSubscription(a:PendingSubscriptionPurchase,b:PendingSubscriptionPurchase):boolean {
 return a.key===b.key&&a.actor_id===b.actor_id&&a.possiblyCommitted===b.possiblyCommitted&&JSON.stringify(a.body)===JSON.stringify(b.body)&&JSON.stringify(a.snapshot)===JSON.stringify(b.snapshot);
}

/** The session's current public actor must match the mounted checkout. */
export function providerPurchaseScope(scope:string,actorID:string):boolean{
 try{const value:unknown=JSON.parse(scope);return Array.isArray(value)&&value.length===4&&value[0]==='provider'&&value[2]===actorID;}catch{return false;}
}

export type PurchaseReceiptObservation={state:'committed';order_id:string;payment_id:string}|{state:'missing'|'key_reused'|'in_flight'};
export function parsePurchaseReceipt(raw:unknown):PurchaseReceiptObservation|null{
 if(!obj(raw))return null;
 const keys=Object.keys(raw).sort().join(',');
 if(raw.state==='committed'&&keys==='order_id,payment_id,state'&&opaqueResourceID(raw.order_id)&&opaqueResourceID(raw.payment_id))return{state:raw.state,order_id:raw.order_id,payment_id:raw.payment_id};
 if((raw.state==='missing'||raw.state==='key_reused'||raw.state==='in_flight')&&keys==='state')return{state:raw.state};
 return null;
}
