import test from 'node:test';
import assert from 'node:assert/strict';
import {decodeBookingEntry,restoreBookingStep} from '../lib/booking-receipt-query.ts';

test('booking entry keeps receipt and consultation identities distinct',()=>{
 const parse=value=>decodeBookingEntry(new URLSearchParams(value),'arad');
 for(const query of ['request=x&request=y','request=','request=../id','request=x&id=y',
 'custom=1&request=q','business=a&business=b','realm=other','realm=customer&id=','custom=1&id=booking']){
  assert.equal(parse(query).kind,'invalid',query);
 }
 assert.deepEqual(parse('request=breq_22'),{kind:'request',id:'breq_22'});
 assert.deepEqual(parse('custom=1'),{kind:'custom',handle:'arad'});
 assert.deepEqual(parse('business=artist'),{kind:'standard',handle:'artist'});
 assert.deepEqual(parse('id=apt_1'),{kind:'receipt',id:'apt_1'});
 assert.equal(parse('realm=provider&id=apt_1').kind,'provider');
});
test('history cannot manufacture a receipt or recover review without a live quote',()=>{
 for(const step of [0,1,2,3]){
  assert.equal(restoreBookingStep({business:'a',step},'a',true,true),step);
  assert.equal(restoreBookingStep({business:'a',step},'a',false,true),Math.min(1,step));
  assert.equal(restoreBookingStep({business:'a',step},'a',true,false),0);
  assert.equal(restoreBookingStep({business:'a',step},'b',true,true),null);
 }
 for(const step of [-1,1.5,'1',4,5,null])assert.equal(restoreBookingStep({business:'a',step},'a',true,true),null);
});
