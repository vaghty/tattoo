import test from 'node:test';
import assert from 'node:assert/strict';
import { tattooManualBooking, tattooManualReceipt } from '../components/calendar/manual-tattoo.ts';

const selection = { date: '2026-12-29', start: '09:00', end: '10:30' };
const contact = { client_id: 'client_1' };
const input = tattooManualBooking(selection, contact);

test('studio receives a first-class service-free command, never price or browser end', () => {
  assert.deepEqual(input, { kind: 'tattoo_manual', date: selection.date, start: selection.start, duration_minutes: 90, client_id: 'client_1' });
  assert.deepEqual(tattooManualBooking(selection, { new_client: { name: 'مشتری', phone: '09120000000', extra: 'ignored' }, service_id: 'never' }),
    { kind: 'tattoo_manual', date: selection.date, start: selection.start, duration_minutes: 90, new_client: { name: 'مشتری', phone: '09120000000' } });
});

test('studio validates bounded five-minute geometry and exactly one contact', () => {
  for (const bad of [
    {...selection, date:'2026-02-31'}, {...selection, start:'9:00'}, {...selection, start:'09:01'}, {...selection, end:'09:04'},
    {...selection, end:'17:05'}, {...selection, end:'09:01'}, {...selection, end:'08:55'}, {...selection, end:'24:00'}, {...selection, end:''},
  ]) assert.equal(tattooManualBooking(bad, contact), null);
  for (const bad of [{}, { client_id:'' }, { client_id:'c1',new_client:{name:'نام',phone:'09'} }, {new_client:{name:'',phone:'09120000000'}}])
    assert.equal(tattooManualBooking(selection, bad), null);
  assert.equal(tattooManualBooking({...selection,end:'09:05'},contact).duration_minutes,5);
  assert.equal(tattooManualBooking({...selection,end:'17:00'},contact).duration_minutes,480);
});

const receipt = {
  id:'apt_1',kind:'tattoo_manual',client_id:'client_1',client_name:'مشتری',service_id:'',service_name:'جلسه تتو',
  price_rial:'',payment_mode:'none',services:[],status:'confirmed',version:1,customer_booking:false,online_rial:'0',offline_rial:'0',
  starts_at:'2026-12-29T05:30:00Z',ends_at:'2026-12-29T07:00:00Z',
};

test('studio confirmation requires matching immutable command, authoritative UTC interval and payment-free snapshot', () => {
  assert.equal(tattooManualReceipt(receipt,input),true);
  assert.equal(tattooManualReceipt({...receipt,starts_at:'2026-12-29T09:00:00+03:30'},input),true);
  for (const bad of [
    null, {}, {...receipt,kind:undefined}, {...receipt,client_id:'other'}, {...receipt,service_id:'fabricated'},
    {...receipt,price_rial:'0'}, {...receipt,payment_mode:'manual'}, {...receipt,services:[{}]},
    {...receipt,status:'held'}, {...receipt,version:0}, {...receipt,version:4}, {...receipt,customer_booking:true}, {...receipt,online_rial:'1'}, {...receipt,offline_rial:'1'}, {...receipt,customer_booking:undefined}, {...receipt,starts_at:'2026-12-29T05:35:00Z'}, {...receipt,ends_at:'2026-12-29T06:55:00Z'},
  ]) assert.equal(tattooManualReceipt(bad,input),false);
  assert.equal(tattooManualReceipt(receipt,{...input,kind:undefined}),false);
  assert.equal(tattooManualReceipt(receipt,{...input,duration_minutes:60}),false);
});

test('new contact confirmation must name the exact newly submitted customer', () => {
 const command=tattooManualBooking(selection,{new_client:{name:'مشتری',phone:'09120000000'}});
 assert.equal(tattooManualReceipt(receipt,command),true);
 assert.equal(tattooManualReceipt({...receipt,client_name:'مشتری دیگر'},command),false);
});
