import { test } from 'node:test';
import assert from 'node:assert/strict';
import { preferenceDelta, preferenceSnapshot, pushCategories, validQuietHours } from '../lib/notifications/preferences.ts';
const base=()=>({schema_version:1,version:1,push:{appointments:true,consultations:true,reviews:true,reminders:false,subscriptions:false,digest:false},quiet_hours:{enabled:false,start:'22:00',end:'08:00',timezone:'Asia/Tehran'},dispatch_enforced:false});
test('valid account preference response is copied as versioned editable snapshot only',()=>{
 const raw={...base(),sms:false,principal_id:'not-editable'}; const value=preferenceSnapshot(raw);assert.deepEqual(value,base());assert.notEqual(value.push,raw.push);assert.notEqual(value.quiet_hours,raw.quiet_hours);
});
test('unconfirmed policy, invalid time, version and category type fail closed',()=>{
 for(const invalid of [{...base(),dispatch_enforced:true},{...base(),schema_version:2},{...base(),version:0},{...base(),version:1.2},{...base(),version:Number.MAX_SAFE_INTEGER+1},{...base(),quiet_hours:{...base().quiet_hours,timezone:'UTC'}},{...base(),quiet_hours:{...base().quiet_hours,end:'22:00'}},{...base(),quiet_hours:{...base().quiet_hours,start:'۲۲:۰۰'}},...pushCategories.map(key=>({...base(),push:{...base().push,[key]:'false'}}))]) assert.throws(()=>preferenceSnapshot(invalid));
});
test('delta omits read-only account, essential, SMS and unchanged fields',()=>{
 const a=base(),b=preferenceSnapshot(a);assert.equal(preferenceDelta(a,b),null);
 b.push.appointments=false;b.push.digest=true;b.quiet_hours.enabled=true;b.quiet_hours.start='23:30';
 assert.deepEqual(preferenceDelta(a,b),{push:{appointments:false,digest:true},quiet_hours:{enabled:true,start:'23:30'}});assert.deepEqual(a,base());
});
test('quiet hours support midnight crossing and strict canonical distinct times',()=>{
 assert.equal(validQuietHours('22:00','08:00'),true);assert.equal(validQuietHours('00:00','23:59'),true);
 for(const pair of [['22:00','22:00'],['24:00','08:00'],['2:00','08:00'],['22:00','08:60'],['','08:00'],['۲۲:۰۰','08:00']])assert.equal(validQuietHours(...pair),false);
});
