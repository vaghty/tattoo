import {test} from 'node:test';
import assert from 'node:assert/strict';
import {availabilityWindow, futureSlots, loadAvailabilityWindow} from '../lib/availability.ts';
test('bounded windows cross Gregorian boundaries without timezone drift',()=>{
 assert.deepEqual(availabilityWindow('2026-12-30',0,3),['2026-12-30','2026-12-31','2027-01-01']);
 assert.equal(availabilityWindow('2026-11-15',56).length,5);
 assert.deepEqual(availabilityWindow('2026-11-15',61),[]);
});
test('only distinct future server starts survive Tehran midnight and exact expiry',()=>{
 const slots=[{start:'00:00',end:'01:00'},{start:'00:01',end:'01:01'},{start:'00:01',end:'01:01'},{start:'bad',end:''}];
 assert.deepEqual(futureSlots('2026-11-15',slots,Date.parse('2026-11-14T20:30:00Z')),[{start:'00:01',end:'01:01'}]);
 assert.deepEqual(futureSlots('2026-11-14',slots,Date.parse('2026-11-14T20:30:00Z')),[]);
});
test('discovery limits concurrency and preserves date order',async()=>{
 let active=0,peak=0; const dates=availabilityWindow('2026-11-15',0);
 const result=await loadAvailabilityWindow(dates,async date=>{active++;peak=Math.max(peak,active);await new Promise(r=>setTimeout(r,2));active--;return date},new AbortController().signal);
 assert.equal(peak,3);assert.deepEqual(result,dates);
});
test('cancelled discovery starts no requests',async()=>{
 const controller=new AbortController();controller.abort();let calls=0;
 await assert.rejects(loadAvailabilityWindow(['2026-11-15'],async()=>{calls++},controller.signal),{name:'AbortError'});assert.equal(calls,0);
});
test('failed worker stops scheduling remaining dates',async()=>{
 let calls=0;const dates=availabilityWindow('2026-11-15',0);
 await assert.rejects(loadAvailabilityWindow(dates,async()=>{calls++;if(calls===1)throw new Error('offline');await new Promise(r=>setTimeout(r,5));return ''},new AbortController().signal),/offline/);
 await new Promise(r=>setTimeout(r,10));assert.equal(calls,3);
});
