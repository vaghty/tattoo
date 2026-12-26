import type { CommercialProviderPreview, CommercialProviderPreviewTerm } from './api/contract.ts';
import { dynamicVersion } from './catalogue-version.ts';

const record=(v:unknown): v is Record<string,unknown> => typeof v==='object'&&v!==null&&!Array.isArray(v);
const amount=(v:unknown):v is string=>typeof v==='string'&&/^(0|[1-9][0-9]{0,10})$/.test(v)&&BigInt(v)<=10_000_000_000n&&BigInt(v)%10n===0n;
const utc=(v:unknown):v is string=>{
 if(typeof v!=='string'||!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|\+00:00)$/.test(v)||v.startsWith('0000'))return false;
 const d=new Date(v);return Number.isFinite(d.getTime())&&d.toISOString().slice(0,19)===v.slice(0,19);
};
export function parseProviderCommercialQuote(raw:unknown,requested:string):CommercialProviderPreview|null {
 if(!/^[a-z0-9][a-z0-9_-]{0,63}$/.test(requested)||requested==='basic-free'||requested.startsWith('promo-')||!record(raw)||Object.keys(raw).sort().join(',')!=='as_of,offer,sales_available,state'||raw.sales_available!==false||!utc(raw.as_of)||typeof raw.state!=='string'||!['quoted','closed','unavailable'].includes(raw.state))return null;
 if(raw.state!=='quoted')return raw.offer===null?{state:raw.state as 'closed'|'unavailable',as_of:raw.as_of,offer:null,sales_available:false}:null;
 const o=raw.offer;if(!record(o)||o.id!==requested||o.catalogue_version!==dynamicVersion||o.plan!=='pro'||typeof o.base_revision!=='number'||!Number.isSafeInteger(o.base_revision)||o.base_revision<1||typeof o.paid_months!=='number'||!Number.isInteger(o.paid_months)||o.paid_months<1||o.paid_months>24||typeof o.offer_revision!=='string'||!/^[a-z0-9][a-z0-9_-]{0,127}$/.test(o.offer_revision)||!amount(o.base_price_rial)||!amount(o.price_rial)||BigInt(o.price_rial)<=0n||BigInt(o.price_rial)>BigInt(o.base_price_rial)||typeof o.display_name!=='string'||!o.display_name.trim()||o.display_name.length>200||typeof o.description!=='string'||o.description.length>2000||typeof o.recommended!=='boolean')return null;
 const promo=o.promotion_label!==undefined||o.promotion_ends_at!==undefined;
 const keys=['id','offer_revision','catalogue_version','base_revision','plan','paid_months','base_price_rial','price_rial','display_name','description','recommended',...(promo?['promotion_label','promotion_ends_at']:[])].sort().join(',');if(Object.keys(o).sort().join(',')!==keys)return null;
 if(promo){
  if(typeof o.promotion_label!=='string'||!o.promotion_label.trim()||o.promotion_label.length>200||!utc(o.promotion_ends_at)||Date.parse(o.promotion_ends_at)<=Date.parse(raw.as_of)||!/^promo-[a-z0-9][a-z0-9_-]{0,63}-r[1-9][0-9]*$/.test(o.offer_revision)||BigInt(o.price_rial)>=BigInt(o.base_price_rial))return null;
 }else if(o.offer_revision!==o.id+'-r'+o.base_revision||o.price_rial!==o.base_price_rial)return null;
 const offer:CommercialProviderPreviewTerm={id:requested,offer_revision:o.offer_revision,catalogue_version:dynamicVersion,base_revision:o.base_revision,plan:'pro',paid_months:o.paid_months,base_price_rial:o.base_price_rial,price_rial:o.price_rial,display_name:o.display_name,description:o.description,recommended:o.recommended,...(promo?{promotion_label:o.promotion_label as string,promotion_ends_at:o.promotion_ends_at as string}:{})};
 return {state:'quoted',as_of:raw.as_of,offer,sales_available:false};
}
