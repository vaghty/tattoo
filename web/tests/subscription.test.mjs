import test from 'node:test';
import assert from 'node:assert/strict';
import { checkoutReturnFromSetup, parsePlanCatalogue, pricingURL, proDurations, proVersion, readCheckoutSelection } from '../lib/subscription.ts';

const payload = {
 catalogue_version: proVersion, sales_enabled: true, terms: [{ id:'basic-free', plan:'basic', paid_months:0, price_rial:'0' },
  ...proDurations.map(months => ({ id:`pro-${months}m-v1`, plan:'pro', paid_months:months, price_rial:String(months * 9_900_000) }))],
};

test('accepts all server terms and validates rate and versions without inferring activation', ()=>{
 const terms = parsePlanCatalogue(payload);
 assert.deepEqual(terms.pro.map(term => term.paid_months), [1,3,6,9,12,24]);
 assert.equal(terms.pro.at(-1).price_rial, '237600000');
 assert.equal(parsePlanCatalogue({...payload, sales_enabled:false}).sales_enabled, false);
 assert.deepEqual(parsePlanCatalogue({...payload, terms:payload.terms.slice(0, -1)}).pro.map(term => term.paid_months), [1,3,6,9,12]);
 for (const candidate of [
  {...payload, catalogue_version:'wrong'}, {...payload, sales_enabled:'false'}, {...payload, terms:payload.terms.filter(term => term.paid_months !== 12)},
  {...payload, terms:[...payload.terms.slice(0,-1), payload.terms[1]]},
  {...payload, terms:[...payload.terms.slice(0,-1), {...payload.terms.at(-1),price_rial:'1'}]},
 ]) assert.equal(parsePlanCatalogue(candidate), null);
 const legacy = {...payload, catalogue_version:'basic-pro-2026-11-21-v1', sales_enabled:false,
  terms:[payload.terms[0],{...payload.terms[1],id:'pro-monthly-v1'}]};
 assert.equal(parsePlanCatalogue(legacy).pro.length,1);
 assert.equal(parsePlanCatalogue({...legacy,sales_enabled:true}),null);
});

test('recognizes invalid and repeated links without retaining unsafe data', ()=>{
 for (const query of ['ref=', 'ref=x', 'ref=partner-one&ref=partner-two', 'ref=https://example.com']) {
  assert.deepEqual(readCheckoutSelection(new URLSearchParams(query)), {offer:'',invite:'',invalidInvite:true});
 }
 assert.equal(checkoutReturnFromSetup(new URLSearchParams('ref=Partner-One&return=pro&offer=pro-9m-v1&next=external')),
  '/provider/subscription/?offer=pro-9m-v1&ref=partner-one');
 assert.equal(checkoutReturnFromSetup(new URLSearchParams('return=/payment/?confirmed=1')), '');
});

test('returning to pricing retains only a valid normalized referral', ()=>{
 assert.equal(pricingURL({invite:'Partner-One'}), '/pricing/?ref=partner-one');
 assert.equal(pricingURL({invite:'https://example.com/'}), '/pricing/');
 assert.equal(pricingURL({invite:''}), '/pricing/');
});

const baseTerm={id:'basic-free',offer_revision:'basic-free-r1',plan:'basic',paid_months:0,price_rial:'0',base_price_rial:'0',display_name:'پایه',description:'رایگان',recommended:false,discount_percent:0,comparison_price_rial:'0',comparison_kind:'regular',monthly_equivalent_rial:'0',savings_rial:'0',sales_available:false};
const monthly={...baseTerm,id:'pro-monthly',offer_revision:'rev-monthly-1',plan:'pro',paid_months:1,price_rial:'9900000',base_price_rial:'9900000',display_name:'پرو ماهانه',comparison_price_rial:'9900000',monthly_equivalent_rial:'9900000',sales_available:true};
const annual={...monthly,id:'pro-annual',offer_revision:'rev-annual-1',paid_months:12,price_rial:'60000000',base_price_rial:'60000000',display_name:'پرو سالانه',monthly_equivalent_rial:'5000000',recommended:true,discount_percent:49,comparison_price_rial:'118800000',comparison_kind:'annualized_monthly',savings_rial:'58800000'};
const dynamic=(terms=[baseTerm,monthly,annual],sales_enabled=true)=>({catalogue_version:'dynamic-pro-v1',terms,sales_enabled,as_of:'2026-12-26T12:00:00Z',next_known_change_at:terms.map(t=>t.promotion_ends_at).filter(Boolean).sort()[0]??null});
test('dynamic catalogue preserves server order and annual authoritative values, including offerless closed catalogue',()=>{
 const result=parsePlanCatalogue(dynamic([baseTerm,annual,monthly]));
 assert.equal(result.catalogue_version,'dynamic-pro-v1');
 assert.deepEqual(result.pro,[annual,monthly]);
 assert.equal(result.basic.price_rial,'0');
 assert.deepEqual(parsePlanCatalogue(dynamic([baseTerm],false)).pro,[]);
 assert.equal(parsePlanCatalogue(dynamic([baseTerm,{...monthly,id:'pro-two',paid_months:2,offer_revision:'new-rev',price_rial:'7000000',base_price_rial:'7000000',comparison_price_rial:'7000000',monthly_equivalent_rial:'3500000'}])).pro[0].paid_months,2);
});
test('dynamic promotional variants and price changes remain exact and availability is retained',()=>{
 const promo={...annual,offer_revision:'promo-rev',price_rial:'3000000',monthly_equivalent_rial:'250000',discount_percent:95,comparison_price_rial:'60000000',comparison_kind:'regular',savings_rial:'57000000',promotion_label:'جشنواره',promotion_ends_at:'2027-01-01T00:00:00Z',sales_available:false};
 assert.deepEqual(parsePlanCatalogue(dynamic([baseTerm,promo])).pro,[promo]);
 assert.equal(parsePlanCatalogue(dynamic([baseTerm,{...monthly,offer_revision:'new-price',price_rial:'7900000',base_price_rial:'7900000',comparison_price_rial:'7900000',monthly_equivalent_rial:'7900000'}])).pro[0].price_rial,'7900000');
});
test('dynamic catalogue fails closed on malformed financial, identity, term and availability metadata',()=>{
 for(const field of [{price_rial:'-1'},{price_rial:'00'},{price_rial:'1e4'},{price_rial:'9223372036854775808'},{price_rial:9900000},{price_rial:'0'},{price_rial:'11'},{base_price_rial:'1'},{base_price_rial:'10000000010'},{savings_rial:'-1'},{paid_months:0},{paid_months:1.5},{paid_months:25},{monthly_equivalent_rial:'10'},{comparison_price_rial:'10000000'},{discount_percent:1},{savings_rial:'10'},{promotion_label:'جشنواره',promotion_ends_at:'2027-02-30T00:00:00Z'},{promotion_label:'جشنواره'},{offer_revision:'https://example.com'},{offer_revision:undefined},{discount_percent:101},{recommended:'true'},{sales_available:1},{promotion_ends_at:'tomorrow'}]) assert.equal(parsePlanCatalogue(dynamic([baseTerm,{...monthly,...field}])),null,JSON.stringify(field));
 for(const terms of [[],[monthly],[baseTerm,baseTerm],[baseTerm,monthly,monthly],[{...baseTerm,price_rial:'1'}],[baseTerm,{...monthly,plan:'enterprise'}]]) assert.equal(parsePlanCatalogue(dynamic(terms)),null);
 assert.equal(parsePlanCatalogue(dynamic([baseTerm,monthly],false)),null);
});

test('dynamic authoritative clock rejects absent or inconsistent known expiry',()=>{
 const valid=dynamic();assert.equal(parsePlanCatalogue(valid).as_of,valid.as_of);
 for(const candidate of [{...valid,as_of:undefined},{...valid,as_of:'invalid'},{...valid,next_known_change_at:undefined},{...valid,next_known_change_at:'2026-12-26T12:00:00Z'}])assert.equal(parsePlanCatalogue(candidate),null);
});
