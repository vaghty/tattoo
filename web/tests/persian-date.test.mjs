import test from 'node:test';
import assert from 'node:assert/strict';
import { dayInPersianMonth, isDateKey, persianDate, persianMonthCells, persianMonthIndex, shiftDate, tehranCivilWeekday } from '../lib/persian-date.ts';

test('civil date keys are valid Gregorian calendar days, not rollover dates', () => {
 assert.equal(isDateKey('2024-02-29'),true);
 assert.equal(isDateKey('2025-02-29'),false);
 assert.equal(isDateKey('2026-2-01'),false);
 assert.equal(isDateKey('هر تاریخ'),false);
});
test('Nowruz and Persian leap-month edges are calculated without changing the saved ISO key',()=>{
 assert.deepEqual(persianDate('2026-03-21'),{year:1405,month:1,day:1});
 assert.deepEqual(persianDate('2025-03-20'),{year:1403,month:12,day:30});
 const id=persianMonthIndex({year:1404,month:12});
 assert.equal(dayInPersianMonth(id,30,'1900-01-01','2100-12-31'),'2026-03-20');
 assert.equal(dayInPersianMonth(id+1,1,'1900-01-01','2100-12-31'),'2026-03-21');
 assert.equal(dayInPersianMonth(id+1,1,'2026-03-23','2026-03-25'),'2026-03-23');
 assert.equal(dayInPersianMonth(id+1,7,'2026-03-23','2026-03-25'),'2026-03-25');
});
test('month grid is stable with Saturday as first column and no timezone conversion offset',()=>{
 const cells=persianMonthCells('2026-12-04');
 assert.equal(cells.length,42);
 assert.equal(tehranCivilWeekday(cells[0]),0);
 assert.equal(cells.at(-1),shiftDate(cells[0],41));
 assert.deepEqual(cells,persianMonthCells('2026-11-25'));
});
