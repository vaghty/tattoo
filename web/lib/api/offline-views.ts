import type { Realm } from './client';
import type { AuthProfile } from './contract';

// Historical display projections only. They are never Workspace/Booking DTOs,
// booking availability, identity credentials or data for submitting a command.
export const proofTTL=15*60_000,projectionTTL=30*60_000;
const object=(v:unknown): v is Record<string,unknown> => !!v && typeof v==='object' && !Array.isArray(v);
const id=(v:unknown):v is string=>typeof v==='string'&&/^[a-zA-Z0-9_-]{1,120}$/.test(v);
const count=(v:unknown):v is number=>Number.isSafeInteger(v)&&Number(v)>=0&&Number(v)<=1_000_000;
const day=(v:unknown):v is string=> typeof v==='string'&&/^\d{4}-\d{2}-\d{2}$/.test(v);
const clock=(v:unknown):v is string=>typeof v==='string'&&/^(?:[01]\d|2[0-3]):[0-5]\d$|^24:00$/.test(v);
const label=(v:unknown):v is string=>typeof v==='string'&&v.trim().length>0&&v.length<=120;
const home=/^\/v1\/provider\/home\?date=(\d{4}-\d{2}-\d{2})$/;
export type ViewKind='catalogue'|'agenda'|'bookings'|'requests';
export type DeviceBoundary={origin:string;tenant:string;fence:string}|null;
type Timed<T>={at:number;value:T};
type Catalogue={services:{name:string;minutes:number}[];hours:{day:number;intervals:{start:string;end:string}[]}[]};
type Agenda={date:string;total:number;remaining:number;completed:number;days:{date:string;total:number}[]};
type Counts={total:number;active:number;done:number;cancelled:number};
export type SafeViews={catalogue?:Timed<Catalogue>;agenda?:Timed<Agenda>;bookings?:Timed<Counts>;requests?:Timed<Counts>};
export function kindFor(realm:Realm,path:string):ViewKind|null{
 if(realm==='provider'){if(path==='/v1/provider/workspace')return 'catalogue';if(home.test(path))return 'agenda'}
 else{if(path==='/v1/customer/bookings')return 'bookings';if(path==='/v1/customer/booking-requests?cursor=')return 'requests'}
 return null;
}
function catalogue(v:unknown,biz:string):Catalogue|null{
 if(!object(v)||!biz||v.id!==biz||!object(v.document)||!Array.isArray(v.document.services)||!Array.isArray(v.document.week))return null;
 const services=v.published===true?v.document.services.slice(0,50).flatMap(s=>object(s)&&s.archived===false&&label(s.name)&&count(s.duration_minutes)&&s.duration_minutes<=1440?[{name:s.name,minutes:s.duration_minutes}]:[]):[];
 const hours=v.document.week.slice(0,7).flatMap(d=>object(d)&&count(d.day)&&d.day<=6&&Array.isArray(d.intervals)?[{day:d.day,intervals:d.intervals.slice(0,12).flatMap(i=>object(i)&&clock(i.start)&&clock(i.end)&&i.start<i.end?[{start:i.start,end:i.end}]:[])}]:[]);
 return {services,hours};
}
function agenda(v:unknown,biz:string,date:string):Agenda|null{
 if(!object(v)||!biz||!object(v.workspace)||v.workspace.id!==biz||!day(v.date)||v.date!==date||!object(v.summary)||!count(v.summary.total)||!count(v.summary.remaining)||!count(v.summary.completed)||!Array.isArray(v.week))return null;
 return {date:v.date,total:v.summary.total,remaining:v.summary.remaining,completed:v.summary.completed,days:v.week.slice(0,7).flatMap(d=>object(d)&&day(d.date)&&count(d.appointments)?[{date:d.date,total:d.appointments}]:[])};
}
const groups:Record<string,'active'|'done'|'cancelled'>={held:'active',pending:'active',confirmed:'active',in_progress:'active',requested:'active',offered:'active',accepted:'active',payment_pending:'active',payment_failed_retryable:'active',completed:'done',expired:'cancelled',declined:'cancelled',cancelled:'cancelled'};
function counts(v:unknown,field:'state'|'status'):Counts|null{
 if(!object(v)||!Array.isArray(v.items)||v.items.length>1000)return null;
 const out:Counts={total:0,active:0,done:0,cancelled:0};
 for(const item of v.items){if(!object(item))return null;const k=item[field];if(typeof k!=='string'||!Object.hasOwn(groups,k))return null;out[groups[k]]++;out.total++}return out;
}
type Proof={actor:string;biz:string;key:string;device:string;expires:number};
const boundaryKey=(b:DeviceBoundary)=>b?JSON.stringify([b.origin,b.tenant,b.fence]):null;
export function createOfflineViews(realm:Realm,boundary:()=>DeviceBoundary,now=Date.now){
 let proof:Proof|null=null,locked=false,generation=0,revision=0,unreachable=false,views:SafeViews={};
 const paths=new Map<ViewKind,string>(),seq:Partial<Record<ViewKind,number>>={},listeners=new Set<()=>void>();
 const emit=()=>{revision++;for(const fn of listeners)fn()};
 // Once time or device evidence becomes invalid, rolling back the clock or
 // restoring a storage key must not revive the old view or its tickets.
 let lastSeen=now();
 // Subscription reads can shorten the provider preview, never extend the identity proof.
 // Remember a known deadline across same-account profile refreshes.
 let access:{key:string;until:number}|null=null;
 let accessRead=0;
 function subscriptionRead(){
  const current=proof;
  if(realm!=='provider'||!current||locked||current.expires<=now()||current.device!==boundaryKey(boundary()))return null;
  const started=now(),ownGeneration=generation,sequence=++accessRead;
  return (value:unknown)=>{
   if(sequence!==accessRead||generation!==ownGeneration||proof?.key!==current.key)return;
   const active=object(value)&&value.business_id===current.biz&&value.status==='active'&&value.effective===true;
   const duration=active&&typeof value.server_now==='string'&&typeof value.effective_until==='string'
    ?Date.parse(value.effective_until)-Date.parse(value.server_now):0;
   const until=Number.isFinite(duration)&&duration>0?started+duration:0;
   access={key:current.key,until};
   if(until<=now()){generation++;views={};paths.clear()}
   emit();
  };
 }
 function deadline(){
  return proof ? Math.min(proof.expires,access?.key===proof.key?access.until:Infinity) : 0;
 }
 function authorized(){
  const time=now();
  if(proof&&(!Number.isFinite(time)||time<lastSeen||proof.expires<=time||proof.device!==boundaryKey(boundary()))){
   proof=null;generation++;paths.clear();views={};
  }
  lastSeen=time;
  if(proof&&access?.key===proof.key&&access.until<=time){
   if(access.until!==0){access.until=0;generation++;views={};paths.clear()}
   return false;
  }
  return !!proof&&!locked;
 }
 function clear(){access=null;proof=null;locked=false;generation++;paths.clear();views={};emit()}
 function bind(p:Pick<AuthProfile,'realm'|'id'|'memberships'>){
  const b=boundary(),device=boundaryKey(b);
  if(!p||p.realm!==realm||!id(p.id)||!Array.isArray(p.memberships)||!b?.origin||!device||p.memberships.some(m=>!m||!id(m.business_id)||!id(m.location_id)||!id(m.practitioner_id))){clear();return}
  if(realm==='provider'&&(p.memberships.length!==1||(b.tenant&&b.tenant!==p.memberships[0].business_id))){clear();return}
  const members=p.memberships.map(m=>[m.business_id,m.location_id,m.practitioner_id].join('/')).sort();
  const key=JSON.stringify([realm,p.id,members,device]);
  authorized();
  if(!proof||proof.key!==key||proof.expires<=now()){generation++;views={};paths.clear()}
  if(access&&access.key!==key)access=null;
  proof={actor:p.id,biz:realm==='provider'?p.memberships[0].business_id:'',device,key,expires:now()+proofTTL};locked=false;unreachable=false;emit();
 }
 function ticket(path:string){const kind=kindFor(realm,path);if(!kind||!authorized())return null;const n=(seq[kind]??0)+1;seq[kind]=n;return {generation,kind,path,n}}
 function capture(t:ReturnType<typeof ticket>,path:string,v:unknown,owner?:string|null){
  if(!t||!proof||t.generation!==generation||t.path!==path||t.n!==seq[t.kind]||!authorized())return false;
  const k=t.kind,at=now();if(realm==='customer'&&owner!==proof.actor){clear();return false}
  const remove=()=>{delete views[k];paths.delete(k);emit();return false};
  if(k==='catalogue'){const value=catalogue(v,proof.biz);if(!value)return remove();views.catalogue={value,at}}
  else if(k==='agenda'){const value=agenda(v,proof.biz,home.exec(path)![1]);if(!value)return remove();views.agenda={value,at}}
  else{const value=counts(v,k==='bookings'?'status':'state');if(!value)return remove();views[k]={value,at}}
  paths.set(k,path);unreachable=false;emit();return true;
 }
 // A successful workspace read alone does not establish how long access lasts.
 function needsAccess(){return realm==='provider'&&!!proof&&access?.key!==proof.key}
 function read():SafeViews{return authorized()&&!needsAccess()?Object.fromEntries(Object.entries(views).filter(([,v])=>v.at<=now()&&now()-v.at<projectionTTL)):{}}
 return {bind,clear,ticket,capture,read,subscriptionRead,needsAccess,readable:authorized,getVersion:()=>revision,isUnreachable:()=>unreachable,
  lock(){if(!locked){locked=true;generation++;emit()}},changed(){generation++;views={};emit()},
  setUnreachable(v:boolean){if(v!==unreachable){unreachable=v;emit()}},subscribe(fn:()=>void){listeners.add(fn);return()=>{listeners.delete(fn)}},
  until(){return authorized()&&!needsAccess()?Math.min(deadline(),...Object.values(read()).map(x=>x.at+projectionTTL)):0},
  refreshPaths(minAge:number){return authorized()?[...paths].filter(([k])=>!views[k]||now()-views[k]!.at>=minAge).map(([,path])=>path):[]}
 };
}
