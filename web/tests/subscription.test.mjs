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
