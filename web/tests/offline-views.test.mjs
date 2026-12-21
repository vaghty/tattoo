import test from 'node:test';
import assert from 'node:assert/strict';
import {createOfflineViews,kindFor,proofTTL,projectionTTL} from '../lib/api/offline-views.ts';
import {publicDirectory,directoryTTL} from '../lib/api/public-directory-cache.ts';
import {createRefreshGate} from '../lib/api/visible-refresh.ts';
const workspace='/v1/provider/workspace', home='/v1/provider/home?date=2026-12-04',bookings='/v1/customer/bookings',requests='/v1/customer/booking-requests?cursor=',directory='/v1/public/businesses?cursor=&neighborhood=';
const provider=(id='actor-a',biz='biz-a')=>({id,realm:'provider',memberships:[{business_id:biz,location_id:'loc-a',practitioner_id:'member-a'}],phone:'secret-phone',csrf_token:'secret-token'});
const customer=(id='actor-a')=>({id,realm:'customer',memberships:[],name:'secret-person',csrf_token:'secret-token'});
function create(realm='provider',grant=true){
 let time=1000000,device={origin:'https://fixture.test',tenant:'',fence:'1'};const v=createOfflineViews(realm,()=>device,()=>time);
 return {v,advance:n=>{time+=n},boundary:b=>{device=b},bind:()=>{
  v.bind(realm==='provider'?provider():customer());
  if(grant && v.needsAccess())v.subscriptionRead()?.({business_id:'biz-a',status:'active',effective:true,server_now:'2026-12-20T13:00:00Z',effective_until:'2026-12-21T13:00:00Z'});
 }};
}
const row={id:'biz-a',published:true,username:'studio',version:8,document:{name:'Studio',owner_name:'secret-owner',address:'secret-address',neighborhood:'secret-neighborhood',bio:'secret-bio',services:[{id:'secret-id',name:'Haircut',price_rial:'999900',deposit_percent:50,archived:false,duration_minutes:30},{name:'secret-archived',archived:true,duration_minutes:20}],week:[{day:5,intervals:[{start:'09:00',end:'16:00',note:'secret-note'},{start:'junk',end:'24:00'}]}],exceptions:['secret-exception']},csrf_token:'secret-csrf-token'};
const agenda={workspace:row,date:'2026-12-04',summary:{total:9,remaining:2,completed:3,scheduled_rial:'999900'},week:[{date:'2026-12-01',appointments:2,income_rial:'999900'}],calendar:{appointments:[{phone:'secret-phone',name:'secret-client'}],free:[{start:'22:45'}]},notifications:['secret-note']};
test('deny every path except four realm-bound read projections',()=>{
 for(const [realm,path,type] of [['provider',workspace,'catalogue'],['provider',home,'agenda'],['customer',bookings,'bookings'],['customer',requests,'requests']])assert.equal(kindFor(realm,path),type);
 for(const path of ['/v1/customer/auth/refresh','/v1/customer/profile','/v1/customer/bookings/id',requests+'secret','/v1/customer/notifications','/v1/customer/wallet','/v1/admin/ops','/v1/provider/clients','/v1/provider/content','/v1/provider/media/1','/v1/provider/calendar/range?from=2026-01-01','/v1/provider/billing',workspace+'?tenant=b',home+'&book=1'])for(const realm of ['customer','provider'])assert.equal(kindFor(realm,path),null,path);
 assert.equal(kindFor('customer',workspace),null);assert.equal(kindFor('provider',bookings),null);
});
test('unknown, wrong realm, ambiguous membership and unattested origin never authorize',()=>{
 const s=create(),v=s.v;
 for(const p of [null,customer(),{...provider(),id:''},{...provider(),memberships:[]},{...provider(),memberships:[...provider().memberships,...provider().memberships]}]){
  if(p)v.bind(p);assert.equal(v.ticket(workspace),null);assert.deepEqual(v.read(),{});
 }
 s.boundary(null);s.bind();assert.equal(v.ticket(workspace),null);s.boundary({origin:'https://other.test',tenant:'different',fence:'1'});s.bind();assert.equal(v.ticket(workspace),null);
});
test('provider display retains no raw financial, customer, slot, private media or credential data',()=>{
 const s=create(),v=s.v;s.bind();assert.ok(v.capture(v.ticket(home),home,agenda));assert.ok(v.capture(v.ticket(workspace),workspace,row));
 assert.deepEqual(v.read().catalogue.value,{services:[{name:'Haircut',minutes:30}],hours:[{day:5,intervals:[{start:'09:00',end:'16:00'}]}]});
 assert.deepEqual(v.read().agenda.value,{date:'2026-12-04',total:9,remaining:2,completed:3,days:[{date:'2026-12-01',total:2}]});
 assert.doesNotMatch(JSON.stringify(v.read()),/secret|999900|22:45|price|quote|media|booking_id|phone/);
 v.capture(v.ticket(workspace),workspace,{...row,published:false});assert.deepEqual(v.read().catalogue.value.services,[]);
});
test('last good data survives warm interruption, newer data replaces it, and proof expires',()=>{
 const s=create(),v=s.v;s.bind();v.capture(v.ticket(home),home,agenda);const at=v.read().agenda.at;v.setUnreachable(true);assert.ok(v.isUnreachable());assert.equal(v.read().agenda.value.total,9);
 s.advance(61000);assert.deepEqual(v.refreshPaths(60000),[home]);v.capture(v.ticket(home),home,{...agenda,summary:{...agenda.summary,total:10}});assert.ok(!v.isUnreachable());assert.equal(v.read().agenda.value.total,10);assert.ok(v.read().agenda.at>at);
 s.advance(proofTTL);assert.deepEqual(v.read(),{});assert.equal(v.ticket(home),null);
});
test('actor, tenant, origin, storage fence, membership, logout, rotation cancel in-flight tickets',()=>{
 for(const mode of ['logout','actor','lock','tenant','fence','origin','membership']){const s=create(),v=s.v;s.bind();const t=v.ticket(workspace);v.capture(t,workspace,row);
  if(mode==='logout')v.clear();if(mode==='actor')v.bind(provider('actor-b'));if(mode==='lock')v.lock();
  if(mode==='membership')v.bind({...provider(),memberships:[{business_id:'biz-a',location_id:'loc-b',practitioner_id:'member-a'}]});
  if(mode==='tenant')s.boundary({origin:'https://fixture.test',tenant:'b',fence:'1'});if(mode==='fence')s.boundary({origin:'https://fixture.test',tenant:'',fence:'2'});if(mode==='origin')s.boundary({origin:'https://other.test',tenant:'',fence:'1'});
  assert.deepEqual(v.read(),{},mode);assert.equal(v.capture(t,workspace,row),false,mode);
 }
 const s=create(),v=s.v;s.bind();assert.equal(v.capture(v.ticket(home),home,{...agenda,date:'2026-12-05'}),false);assert.equal(v.capture(v.ticket(workspace),workspace,{...row,id:'foreign'}),false);
});
test('visibility requires re-verification; writes invalidate but are never scheduled',()=>{
 const s=create(),v=s.v;s.bind();v.capture(v.ticket(home),home,agenda);const t=v.ticket(home);v.lock();assert.deepEqual(v.read(),{});assert.deepEqual(v.refreshPaths(0),[]);s.bind();
 assert.equal(v.read().agenda.value.total,9);assert.equal(v.capture(t,home,agenda),false);const next=v.ticket(home);v.changed();assert.deepEqual(v.read(),{});assert.equal(v.capture(next,home,agenda),false);assert.deepEqual(v.refreshPaths(0),[home]);
});
test('data expiry applies even while valid actor proof is renewed',()=>{
 const s=create(),v=s.v;s.bind();v.capture(v.ticket(home),home,agenda);for(let n=0;n<projectionTTL/(proofTTL/2);n++){s.advance(proofTTL/2);s.bind()}assert.deepEqual(v.read(),{});
});
test('only recognized aggregate statuses from owned customer lists survive',()=>{
 const s=create('customer'),v=s.v;s.bind();
 assert.ok(v.capture(v.ticket(bookings),bookings,{items:[{id:'secret-id',status:'confirmed',service_name:'secret-name',total_rial:'999900'},{status:'cancelled',body:'secret-text'}]},'actor-a'));
 assert.deepEqual(v.read().bookings.value,{total:2,active:1,done:0,cancelled:1});
 v.capture(v.ticket(requests),requests,{items:[{state:'offered',note:'secret',attachments:['secret'],quote:{token:'secret'}}]},'actor-a');
 assert.doesNotMatch(JSON.stringify(v.read()),/secret|999900/);v.capture(v.ticket(requests),requests,{items:[{state:'hasOwnProperty'}]},'actor-a');assert.equal(v.read().requests,undefined);v.bind(customer('b'));assert.deepEqual(v.read(),{});
});
test('wrong or missing owner fails closed, including older backend versions',()=>{
 for(const owner of [undefined,null,'actor-b']){const s=create('customer'),v=s.v;s.bind();const data={items:[{status:'confirmed'}]};assert.ok(v.capture(v.ticket(bookings),bookings,data,'actor-a'));assert.equal(v.capture(v.ticket(bookings),bookings,data,owner),false);assert.deepEqual(v.read(),{})}
});
test('late successful GET cannot overwrite a more recent issue',()=>{
 const s=create(),v=s.v;s.bind();const old=v.ticket(home),fresh=v.ticket(home);assert.ok(v.capture(fresh,home,{...agenda,summary:{...agenda.summary,total:12}}));assert.equal(v.capture(old,home,agenda),false);assert.equal(v.read().agenda.value.total,12);
});
function storage(){const map=new Map();return {getItem:k=>map.get(k)??null,setItem:(k,v)=>map.set(k,v),removeItem:k=>map.delete(k),map}}
test('cold restart reads only unfiltered first-page public projections; no search or history',()=>{
 const store=storage();let at=10;const d=publicDirectory(store,()=>at);
 for(const p of [workspace,directory+'Place',directory.replace('cursor=','cursor=next')])d.save(p,[row]);assert.equal(store.map.size,0);
 d.save(directory,[row,{...row,published:false,username:'hidden'},{...row,username:'../../account'}]);assert.equal(store.map.size,1);assert.doesNotMatch([...store.map.values()][0],/secret|999900|csrf|address|price|hidden|\.\.\//);
 assert.deepEqual(publicDirectory(store,()=>at).read()?.cards,[{kind:'unknown',username:'studio',name:'Studio',services:1,preview:{name:'Haircut',minutes:30}}]);at+=directoryTTL;assert.equal(d.read(),null);assert.equal(store.map.size,0);
});
test('corrupt data, future clocks, unsupported storage and quota failures do not leak or block live use',()=>{
 const s=storage(),d=publicDirectory(s,()=>1);d.save(directory,[row]);const k=[...s.map.keys()][0];
 for(const v of ['bad',JSON.stringify({at:2,cards:[]}),JSON.stringify({at:1,cards:[{username:'//evil',name:'name',services:0}]}),'x'.repeat(32001)]){s.setItem(k,v);assert.equal(d.read(),null);assert.equal(s.map.size,0)}
 const disabled={getItem(){throw Error()},removeItem(){throw Error()},setItem(){throw Error()}};const no=publicDirectory(disabled);no.save(directory,[row]);assert.equal(no.read(),null);
});
test('visible refresh coalesces hints, cannot overlap, and stops when hidden, offline or closed',async()=>{
 let allowed=true,inFlight=0,peak=0,release;const calls=[],first=new Promise(ok=>release=ok);
 const g=createRefreshGate(async force=>{peak=Math.max(peak,++inFlight);calls.push(force);if(calls.length===1)await first;inFlight--},()=>allowed,1);
 g.schedule();g.schedule(true);await new Promise(r=>setTimeout(r,15));assert.deepEqual(calls,[true]);g.schedule(true);g.schedule();release();await new Promise(r=>setTimeout(r,20));assert.deepEqual(calls,[true,true]);assert.equal(peak,1);allowed=false;g.schedule(true);await new Promise(r=>setTimeout(r,8));allowed=true;g.schedule();g.close();await new Promise(r=>setTimeout(r,8));assert.deepEqual(calls,[true,true]);
});

test('mixed public directory excludes studio services, phone numbers and stale schemas',()=>{
 const store=storage(), cache=publicDirectory(store,()=>100);
 cache.save(directory,[{...row,business_type:'tattoo'},{...row,business_type:'salon',username:'salon'},
  {...row,username:'۰۹۱۲۱۲۳۴۵۶۷'},{...row,document:{...row.document,name:'تماس ۰۹۱۲ ۱۲۳ ۴۵۶۷'}}]);
 const cards=cache.read().cards;
 assert.equal(cards.length,2);
 assert.deepEqual(cards[0],{kind:'tattoo',username:'studio',name:'Studio',services:0,preview:null});
 assert.equal(cards[1].preview.minutes,30);
 store.setItem('vaghty-public-directory-1',JSON.stringify({at:100,cards}));
 assert.equal(cache.read(),null);
 assert.equal(store.map.size,0);
});

test('public snapshots exclude contact text even across mixed digits and separators',()=>{
 const store=storage(), cache=publicDirectory(store,()=>100);
 for(const contact of ['۰۹۱۲‌۱۲۳‌۴۵۶۷','٠٩١٢\u00a0123\u200f۴۵۶۷','0912_123_4567','artist@example.test']){
  cache.save(directory,[{...row,document:{...row.document,name:contact}},
   {...row,document:{...row.document,services:[{...row.document.services[0],name:contact}]}}]);
  assert.deepEqual(cache.read()?.cards,[{kind:'unknown',username:'studio',name:'Studio',services:1,preview:null}]);
  assert.ok(![...store.map.values()][0].includes(contact));
 }
});

test('tampered snapshots containing extra private fields or malformed previews are evicted',()=>{
 const store=storage(), cache=publicDirectory(store,()=>100);
 cache.save(directory,[row]);
 const [key,raw]=[...store.map][0];
 for(const patch of [v=>v.query='secret',v=>v.cards[0].address='secret',v=>v.cards[0].preview.price=99,v=>v.cards[0].preview.minutes=-1]){
  const snapshot=JSON.parse(raw);
  patch(snapshot);
  store.setItem(key,JSON.stringify(snapshot));
  assert.equal(cache.read(),null);
  assert.equal(store.map.size,0);
 }
});

test('expired, rolled-back or replaced evidence cannot resurrect a projection or pending capture',()=>{
 for(const mode of ['expiry','rollback','device']){
  const s=create(),v=s.v;
  s.bind();
  assert.ok(v.capture(v.ticket(workspace),workspace,row));
  const pending=v.ticket(home);
  if(mode==='device')s.boundary({origin:'https://fixture.test',tenant:'',fence:'2'});
  else s.advance(mode==='expiry'?proofTTL:-1);
  assert.equal(v.readable(),false,mode);
  if(mode==='device')s.boundary({origin:'https://fixture.test',tenant:'',fence:'1'});
  else s.advance(mode==='expiry'?-proofTTL:1);
  assert.deepEqual(v.read(),{},mode);
  s.bind();
  assert.equal(v.capture(pending,home,agenda),false,mode);
  assert.deepEqual(v.read(),{},mode);
  assert.ok(v.capture(v.ticket(workspace),workspace,row));
 }
});

test('observed provider subscription bounds offline reads across profile refreshes and interrupted requests',()=>{
 const s=create(),v=s.v;s.bind();
 const active={business_id:'biz-a',status:'active',effective:true,server_now:'2026-12-20T13:00:00Z',effective_until:'2026-12-20T13:00:06Z'};
 const earlier=v.subscriptionRead(),latest=v.subscriptionRead();
 s.advance(2000);
 latest(active);
 earlier({...active,effective_until:'2031-12-20T13:00:06Z'});
 assert.ok(v.capture(v.ticket(workspace),workspace,row));
 s.bind();
 assert.equal(v.until(),1006000);
 const ticket=v.ticket(workspace);
 s.advance(4000);
 assert.deepEqual(v.read(),{});
 s.bind();
 assert.equal(v.ticket(workspace),null);
 assert.equal(v.capture(ticket,workspace,row),false);
 v.subscriptionRead()(active);
 assert.deepEqual(v.read(),{});
 assert.ok(v.capture(v.ticket(workspace),workspace,row));
 assert.equal(v.until(),1012000);
});

test('wrong, inactive, malformed and stale subscription responses cannot revive a private preview',()=>{
 const active={business_id:'biz-a',status:'active',effective:true,server_now:'2026-12-20T13:00:00Z',effective_until:'2031-12-20T13:00:00Z'};
 for(const value of [null,{...active,business_id:'other'},{...active,effective:false},{...active,status:'inactive'},{...active,effective_until:'invalid'}]){
  const s=create(),v=s.v;s.bind();
  const old=v.subscriptionRead();
  v.capture(v.ticket(workspace),workspace,row);
  v.subscriptionRead()(value);
  old(active);
  assert.deepEqual(v.read(),{});
  assert.equal(v.ticket(home),null);
  v.bind(provider('actor-b','biz-b'));
  assert.ok(v.ticket(home));
 }
 const c=create('customer');c.bind();
 assert.equal(c.v.subscriptionRead(),null);
});

test('no provider preview until a matching active subscription bounds the projection',()=>{
 const s=create('provider',false),v=s.v;s.bind();
 assert.ok(v.capture(v.ticket(workspace),workspace,row));
 assert.equal(v.needsAccess(),true);
 const accept=v.subscriptionRead();
 s.advance(2000);
 assert.deepEqual(v.read(),{});
 assert.equal(v.until(),0);
 accept({business_id:'biz-a',status:'active',effective:true,server_now:'2026-12-20T13:00:00Z',effective_until:'2026-12-20T13:00:03Z'});
 assert.ok(v.read().catalogue);
 s.advance(1000);
 assert.deepEqual(v.read(),{});
});
