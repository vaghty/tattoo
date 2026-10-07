import { test } from 'node:test';
import assert from 'node:assert/strict';
import { visibleDates, monthStart, nextMonth, canSelect, closeRange, openRange, canMoveAppointment } from '../components/calendar/model.ts';
test('Persian month boundaries and Saturday weeks remain independent of browser timezone', () => {
 assert.equal(monthStart('2026-10-03'), '2026-09-23');
 assert.equal(nextMonth('2026-10-03', 1), '2026-10-23');
 assert.equal(nextMonth('2026-10-03', -1), '2026-08-23');
 assert.deepEqual(visibleDates('2026-10-04', 'week'), ['2026-10-03','2026-10-04','2026-10-05','2026-10-06','2026-10-07','2026-10-08','2026-10-09']);
 const dates=visibleDates('2026-10-03','month');assert.equal(dates[0],'2026-09-19');assert.equal(dates.at(-1),'2026-10-23');assert.equal(dates.length,35);
});
test('selection cannot cross a hold or a closed break', () => {
 const day={date:'2026-10-03',spans:[{start:'09:00',end:'10:00',state:'free'},{start:'10:00',end:'10:30',state:'locked'},{start:'10:30',end:'11:00',state:'free'}]};
 assert.equal(canSelect(day,540,600),true);assert.equal(canSelect(day,595,635),false);
});
test('closing a range preserves split shifts and other dates without mutating source', () => {
 const doc={week:[{day:6,intervals:[{start:'09:00',end:'12:00'},{start:'13:00',end:'18:00'}]}],exceptions:[{date:'2026-10-04',intervals:[]}]};
 const changed=closeRange(doc,{date:'2026-10-03',start:'10:00',end:'11:00'});
 assert.deepEqual(changed.exceptions[1].intervals,[{start:'09:00',end:'10:00'},{start:'11:00',end:'12:00'},{start:'13:00',end:'18:00'}]);assert.equal(doc.exceptions.length,1);
 assert.deepEqual(closeRange(changed,{date:'2026-10-03',start:'09:00',end:'18:00'}).exceptions[1].intervals,[]);
 assert.throws(()=>closeRange(doc,{date:'2026-10-03',start:'11:00',end:'10:00'}));
});

test('reopening merges adjacent hours and preserves other dates and break gaps', () => {
 const doc={week:[{day:6,intervals:[{start:'09:00',end:'12:00'},{start:'13:00',end:'18:00'}]}],exceptions:[{date:'2026-10-04',intervals:[]}]};
 const closed=closeRange(doc,{date:'2026-10-03',start:'10:00',end:'11:00'});
 const reopened=openRange(closed,{date:'2026-10-03',start:'10:00',end:'11:00'});
 assert.deepEqual(reopened.exceptions[1].intervals,doc.week[0].intervals);
 assert.deepEqual(reopened.exceptions[0],doc.exceptions[0]);assert.equal(closed.exceptions[1].intervals.length,3);
 const extended=openRange(doc,{date:'2026-10-03',start:'18:00',end:'19:00'});
 assert.deepEqual(extended.exceptions[1].intervals,[{start:'09:00',end:'12:00'},{start:'13:00',end:'19:00'}]);
 const holiday={week:doc.week,exceptions:[{date:'2026-10-03',intervals:[]}]};
 assert.deepEqual(openRange(holiday,{date:'2026-10-03',start:'10:00',end:'10:30'}).exceptions[0].intervals,[{start:'10:00',end:'10:30'}]);
 assert.throws(()=>openRange(doc,{date:'2026-10-03',start:'23:30',end:'24:00'}));
});

test('appointment dragging preserves capacity including overlapping its own old position',()=>{
 const day={date:'2099-01-01',spans:[{start:'09:00',end:'10:00',state:'free'},{start:'10:00',end:'11:00',state:'booked'},{start:'11:00',end:'12:00',state:'free'},{start:'12:00',end:'12:30',state:'locked'}]};
 const a={starts_at:'2099-01-01T10:00:00+03:30',ends_at:'2099-01-01T11:00:00+03:30'};
 assert.equal(canMoveAppointment(day,a,day.date,570,630),true);
 assert.equal(canMoveAppointment(day,a,day.date,660,720),true);
 assert.equal(canMoveAppointment(day,a,day.date,690,750),false);
 assert.equal(canMoveAppointment(day,a,day.date,510,570),false);
 assert.equal(canMoveAppointment(day,a,'2099-01-02',600,660),false);
 assert.equal(canMoveAppointment({...day,date:'2020-01-01'},a,'2020-01-01',660,720),false);
});
