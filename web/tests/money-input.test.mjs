import test from 'node:test';
import assert from 'node:assert/strict';
import { normalizeAmount, rialToTomanInput, tomanInputToRial } from '../lib/money-input.ts';

test('Toman entry converts Persian, Arabic and grouped pasted amounts exactly to Rial',()=>{
 assert.equal(tomanInputToRial('۲۵۰٬۰۰۰'),'2500000');
 assert.equal(tomanInputToRial('٢٥٠,٠٠٠'),'2500000');
 assert.equal(tomanInputToRial('۱۰۰٫۵'),'1005');
 assert.equal(tomanInputToRial('0'),'0');
 assert.equal(tomanInputToRial(''),'');
 assert.equal(normalizeAmount('۲۵۰ ۰۰۰'),'250000');
});
test('editing preserves legacy single-Rial precision and never rounds money',()=>{
 for(const amount of ['1','9','10','1005','100000000000','9007199254740993'])assert.equal(tomanInputToRial(rialToTomanInput(amount)),amount);
 for(const invalid of ['-1','1e3','1.23','hello'])assert.throws(()=>tomanInputToRial(invalid));
});
