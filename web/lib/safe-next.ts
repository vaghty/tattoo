import { checkoutReturnFromSetup, checkoutSetupURL, checkoutURL, opaqueResourceID, readCheckoutSelection } from './checkout-links.ts';

export function safeNext(value:string|null,realm:"customer"|"provider") {
  const fallback=realm==='provider'?'/':'/account/';
  if(!value||!value.startsWith('/')||value.startsWith('//')||value.includes('\\'))return fallback;
  let url:URL;try{url=new URL(value,window.location.origin)}catch{return fallback}
  const allowed=realm==='provider'?['/','/provider/','/provider/setup/','/provider/calendar/','/provider/calendar/history/','/provider/services/','/provider/hours/','/provider/clients/','/provider/account/','/provider/profile/','/provider/money/','/provider/campaigns/','/provider/offers/','/provider/reports/','/provider/subscription/','/pricing/','/payment/','/booking/']:['/account/'];
  if(url.origin!==window.location.origin||!allowed.includes(url.pathname))return fallback;
  if (realm === 'provider' && url.pathname === '/provider/subscription/') return checkoutURL(readCheckoutSelection(url.searchParams));
  if (realm === 'provider' && url.pathname === '/provider/setup/' && checkoutReturnFromSetup(url.searchParams)) {
    return checkoutSetupURL(readCheckoutSelection(url.searchParams));
  }
  // Resource returns retain only a bounded opaque identifier and the fixed realm.
  if(realm==='provider'&&(url.pathname==='/payment/'||url.pathname==='/booking/')){
    const id=url.searchParams.get('id');
    if(url.searchParams.getAll('id').length!==1||url.searchParams.getAll('realm').length!==1||url.searchParams.get('realm')!=='provider'||!opaqueResourceID(id))return fallback;
    const query=new URLSearchParams({realm:'provider',id});
    if(url.pathname==='/payment/'&&url.searchParams.getAll('start').length===1&&url.searchParams.get('start')==='1')query.set('start','1');
    return url.pathname+'?'+query;
  }
  if(realm==='provider'&&url.pathname==='/provider/calendar/'){
    const query=new URLSearchParams(),date=url.searchParams.get('date'),appointment=url.searchParams.get('appointment');
    if(url.searchParams.getAll('date').length===1&&date&&/^\d{4}-\d{2}-\d{2}$/.test(date))query.set('date',date);
    if(url.searchParams.getAll('appointment').length===1&&appointment&&/^[A-Za-z][A-Za-z0-9_]{1,100}$/.test(appointment))query.set('appointment',appointment);
    return url.pathname+(query.size?'?'+query:'');
  }
  if(realm==='provider'&&url.pathname==='/provider/calendar/history/'){
    const status=url.searchParams.get('status');
    if(url.searchParams.getAll('status').length===1&&status&&['confirmed','in_progress','completed','cancelled'].includes(status))return url.pathname+'?status='+status;
  }
  // Preserve only a known plan selection. Authentication never registers interest.
  if(realm==='provider'&&url.pathname==='/pricing/'&&url.searchParams.getAll('plan').length===1){
    const plan=url.searchParams.get('plan');
    if(plan==='pro'||plan==='enterprise')return `/pricing/?plan=${plan}`;
  }
  return url.pathname;
}
