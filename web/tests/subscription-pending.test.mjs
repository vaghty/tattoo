import test from 'node:test';
import assert from 'node:assert/strict';
import {parsePendingSubscription,readPendingSubscription,persistPendingSubscription,clearPendingSubscription} from '../lib/subscription-pending.ts';
const storage=()=>{const m=new Map();return {getItem:k=>m.get(k)??null,setItem:(k,v)=>m.set(k,v),removeItem:k=>m.delete(k)}};
test('retired legacy and immutable dynamic request survive independently of catalogue',()=>{
 const old={key:'old-key-123',body:{offer_id:'pro-3m-v1',invite_code:'partner-a'}};
 assert.deepEqual(parsePendingSubscription(JSON.stringify(old)),{state:'pending',attempt:{...old,possiblyCommitted:true}});
 const dynamic={key:'new-key-123',body:{offer_id:'custom-pro',offer_revision:'promo-winter-r2',expected_price_rial:'3000000'},possiblyCommitted:true,snapshot:{price_rial:'3000000',paid_months:12}};
 const s=storage();persistPendingSubscription(s,'business-a',dynamic);assert.deepEqual(readPendingSubscription(s,'business-a'),{state:'pending',attempt:dynamic});assert.throws(()=>clearPendingSubscription(s,'business-a',{...dynamic,key:'different-key'}));
 clearPendingSubscription(s,'business-a',dynamic);assert.deepEqual(readPendingSubscription(s,'business-a'),{state:'empty'});
});
test('partial, malformed and altered immutable terms fail closed',()=>{
 const base={key:'old-key-123',body:{offer_id:'custom-pro',offer_revision:'promo-winter-r2',expected_price_rial:'3000000'},possiblyCommitted:true};
 for(const body of [{offer_id:'basic-free'},{offer_id:'promo-winter-r2'},{offer_id:'custom-pro',offer_revision:'x'},{offer_id:'custom-pro',expected_price_rial:'3000000'},{...base.body,expected_price_rial:'03000000'},{...base.body,provider_id:2},{...base.body,invite_code:'partner-a',referral_code:'partner-b'}])assert.equal(parsePendingSubscription(JSON.stringify({...base,body})).state,'invalid');
 assert.equal(parsePendingSubscription(JSON.stringify({...base,snapshot:{price_rial:'4000000',paid_months:12}})).state,'invalid');
 assert.equal(parsePendingSubscription('{malformed').state,'invalid');
 assert.throws(()=>persistPendingSubscription({setItem(){},getItem(){return null},removeItem(){}},'key',base));
});
test('stable custom IDs survive navigation but cannot turn public URLs into entitlement', async()=>{
 const {readCheckoutSelection,checkoutURL,checkoutReturnFromSetup}=await import('../lib/checkout-links.ts');
 const selection=readCheckoutSelection(new URLSearchParams('offer=pro-special_7&ref=partner-a'));
 assert.equal(checkoutURL(selection),'/provider/subscription/?offer=pro-special_7&ref=partner-a');
 assert.equal(checkoutReturnFromSetup(new URLSearchParams('return=pro&offer=pro-special_7')),'/provider/subscription/?offer=pro-special_7');
 for(const id of ['basic-free','promo-winter-r2','../../evil','UPPER','a'.repeat(65)])assert.equal(readCheckoutSelection(new URLSearchParams({offer:id})).offer,'');
 assert.equal(readCheckoutSelection(new URLSearchParams('offer=pro-a&offer=pro-b')).offer,'');
});
test('durable attempt and session scope fail closed after account change',async()=>{
 const {providerPurchaseScope,samePendingSubscription}=await import('../lib/subscription-pending.ts');
 const a={key:'safe-key-123',actor_id:'provider-a',body:{offer_id:'pro-monthly'},possiblyCommitted:true,snapshot:{price_rial:'9900000',paid_months:1}};
 assert.equal(parsePendingSubscription(JSON.stringify({...a,possiblyCommitted:false})).state,'invalid');
 assert.equal(providerPurchaseScope(JSON.stringify(['provider',12,'provider-a',null]),'provider-a'),true);
 for(const scope of ['',JSON.stringify(['provider',12,'provider-b',null]),JSON.stringify(['customer',12,'provider-a',null]),'{}'])assert.equal(providerPurchaseScope(scope,'provider-a'),false);
 assert.equal(samePendingSubscription(a,{...a,actor_id:'provider-b'}),false);
 assert.equal(samePendingSubscription(a,{...a,snapshot:{...a.snapshot,price_rial:'99000000'}}),false);
 assert.throws(()=>clearPendingSubscription(storage(),'empty',a));
});
test('receipt observation only accepts exact committed IDs or exact unknown state',async()=>{
 const {parsePurchaseReceipt}=await import('../lib/subscription-pending.ts');
 assert.deepEqual(parsePurchaseReceipt({state:'committed',order_id:'order_a',payment_id:'payment_a'}),{state:'committed',order_id:'order_a',payment_id:'payment_a'});
 for(const state of ['missing','key_reused','in_flight'])assert.deepEqual(parsePurchaseReceipt({state}),{state});
 for(const value of [{state:'committed',order_id:'order_a'},{state:'missing',order_id:'order_a'},{state:['missing']},{state:'paid'},{state:'committed',order_id:'javascript:abc',payment_id:'payment_a'},{state:'committed',order_id:'order_a',payment_id:'payment_a',token:'secret'}])assert.equal(parsePurchaseReceipt(value),null);
});
