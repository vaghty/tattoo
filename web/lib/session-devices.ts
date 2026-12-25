import type {SessionDevice,SessionDevicePage} from './api/contract';
const validID=(value:unknown):value is string=>typeof value==='string'&&/^ses_[0-7][0-9A-HJKMNP-TV-Z]{25}$/.test(value);
export function validSessionName(value:string) {
  const text=value.trim();
  return [...text].length>=1&&[...text].length<=64&&new TextEncoder().encode(text).length<=256&&
    !/[<>\p{Cc}]/u.test(text)&&![...text].some(c=>/\p{Cf}/u.test(c)&&c!=='\u200c'&&c!=='\u200d')&&
    !/[\uD800-\uDFFF]/u.test(text);
}
// The API serializes Go time.Time as RFC3339Nano. Reject partial dates and
// Date.parse's silent normalization of impossible calendar days.
const isDate=(value:unknown):value is string=>{
  if(typeof value!=='string')return false;
  const match=/^(\d{4})-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])T(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.[0-9]{1,9})?(?:Z|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9])$/.exec(value);
  if(!match||match[0]!==value)return false;
  const year=Number(match[1]), month=Number(match[2]), day=Number(match[3]);
  const leap=year%4===0&&(year%100!==0||year%400===0);
  return day<=[31,leap?29:28,31,30,31,30,31,31,30,31,30,31][month-1]&&Number.isFinite(Date.parse(value));
};
export function sessionDevice(value:unknown):SessionDevice {
  const d=value as Partial<SessionDevice>|null;
  if(!d||!validID(d.id)||typeof d.name!=='string'||(d.name!==''&&!validSessionName(d.name))||
    !Number.isSafeInteger(d.version)||d.version!<1||typeof d.current!=='boolean'||typeof d.push_registered!=='boolean'||
    !isDate(d.created_at)||!isDate(d.expires_at)||(d.last_authenticated_at!==null&&!isDate(d.last_authenticated_at)))throw new Error('Invalid session response');
  // Select only the documented display metadata; never retain extra fields.
  return {id:d.id,name:d.name,version:d.version!,current:d.current,created_at:d.created_at,last_authenticated_at:d.last_authenticated_at!,expires_at:d.expires_at,push_registered:d.push_registered};
}
export function sessionPage(value:unknown,before=''):SessionDevicePage {
  const p=value as Partial<SessionDevicePage>|null;
  if(!p||!Array.isArray(p.items)||p.items.length>30||typeof p.next_cursor!=='string'||(p.next_cursor!==''&&!validID(p.next_cursor)))throw new Error('Invalid session page');
  const items=p.items.map(sessionDevice);
  if(new Set(items.map(v=>v.id)).size!==items.length||items.filter(v=>v.current).length>1||
    items.some((v,i)=>i>0&&items[i-1].id<=v.id||!!before&&v.id>=before)||
    (p.next_cursor!==''&&(items.length!==30||p.next_cursor!==items.at(-1)?.id)))throw new Error('Invalid session page');
  if(!before&&p.next_cursor===''&&items.filter(v=>v.current).length!==1)throw new Error('Incomplete current session');
  return {items,next_cursor:p.next_cursor};
}
export function mergeSessionPages(previous:SessionDevicePage,next:SessionDevicePage):SessionDevicePage {
  const items=[...previous.items,...next.items];
  if(!previous.next_cursor||items.some((v,i)=>i>0&&items[i-1].id<=v.id)||items.filter(v=>v.current).length>1||
    (!next.next_cursor&&items.filter(v=>v.current).length!==1))throw new Error('Inconsistent session pages');
  return {items,next_cursor:next.next_cursor};
}
export const sessionRoster=(page:SessionDevicePage)=>JSON.stringify(page.items.map(v=>[v.id,v.current]).sort(([a],[b])=>String(a).localeCompare(String(b))));
export const sessionName=(device:SessionDevice)=>device.name|| (device.current?'نشست فعلی':'نشست بدون نام');
