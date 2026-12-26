import test from 'node:test';
import assert from 'node:assert/strict';
import { parseProviderCommercialQuote } from '../lib/provider-commercial-quote.ts';
const base={state:'quoted',as_of:'2026-12-26T12:00:00Z',sales_available:false,offer:{id:'pro-annual',offer_revision:'pro-annual-r1',catalogue_version:'dynamic-pro-v1',base_revision:1,plan:'pro',paid_months:12,base_price_rial:'60000000',price_rial:'60000000',display_name:'پرو',description:'',recommended:true}};
test('account quote validates exact requested offer and truthful closed state',()=>{
 assert.deepEqual(parseProviderCommercialQuote(base,'pro-annual'),base);
 assert.equal(parseProviderCommercialQuote(base,'pro-monthly'),null);
 assert.deepEqual(parseProviderCommercialQuote({...base,state:'closed',offer:null},'pro-annual'),{state:'closed',as_of:base.as_of,sales_available:false,offer:null});
 assert.equal(parseProviderCommercialQuote({...base,sales_available:true},'pro-annual'),null);
 assert.equal(parseProviderCommercialQuote({...base,state:['closed'],offer:null},'pro-annual'),null);
 assert.equal(parseProviderCommercialQuote({...base,as_of:'2026-02-31T12:00:00Z'},'pro-annual'),null);
 assert.equal(parseProviderCommercialQuote({...base,offer:{...base.offer,id:'bad id'}},'bad id'),null);
 assert.equal(parseProviderCommercialQuote({...base,offer:{...base.offer,display_name:'  '}},'pro-annual'),null);
 for(const offer of [{...base.offer,price_rial:'3000000'},{...base.offer,price_rial:'060000000'},{...base.offer,offer_revision:'other'},{...base.offer,base_revision:0},{...base.offer,paid_months:25}])assert.equal(parseProviderCommercialQuote({...base,offer},'pro-annual'),null);
});
test('promoted quote is exact and expires at the server timestamp',()=>{
 const offer={...base.offer,price_rial:'3000000',offer_revision:'promo-winter-r1',promotion_label:'جشنواره',promotion_ends_at:'2026-12-26T13:00:00Z'};
 assert.equal(parseProviderCommercialQuote({...base,offer},'pro-annual').offer.price_rial,'3000000');
 assert.equal(parseProviderCommercialQuote({...base,offer:{...offer,promotion_ends_at:base.as_of}},'pro-annual'),null);
 assert.equal(parseProviderCommercialQuote({...base,offer:{...offer,promotion_label:undefined}},'pro-annual'),null);
 assert.equal(parseProviderCommercialQuote({...base,offer:{...offer,promotion_label:'  '}},'pro-annual'),null);
});
