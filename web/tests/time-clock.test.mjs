import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseClock, dialValue } from '../lib/time-clock.ts';
test('24 hour direct entry accepts Persian digits and rejects invalid wall clocks',()=>{
 assert.equal(parseClock('۲۳:۵۹'),'23:59');assert.equal(parseClock('٠٠:٠٠'),'00:00');assert.equal(parseClock('9:05'),'09:05');
 for(const input of ['24:00','13:60','12:5','-1:00','3 PM',''])assert.equal(parseClock(input),null);
});
test('two-ring clock maps every hour and exact minutes correctly',()=>{
 for(let h=0;h<24;h++){const r=h===0||h>12?64:101,a=(h%12)/12*Math.PI*2;assert.equal(dialValue(Math.sin(a)*r,-Math.cos(a)*r,'hours'),h)}
 for(let m=0;m<60;m++){const a=m/60*Math.PI*2;assert.equal(dialValue(Math.sin(a)*101,-Math.cos(a)*101,'minutes'),m)}
});
