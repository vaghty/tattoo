export function safeNext(value:string|null,realm:"customer"|"provider") {
  const fallback=realm==='provider'?'/':'/account/';
  if(!value||!value.startsWith('/')||value.startsWith('//')||value.includes('\\'))return fallback;
  const url=new URL(value,window.location.origin);
  const allowed=realm==='provider'?['/','/provider/','/provider/setup/','/provider/calendar/','/provider/services/','/provider/hours/','/provider/clients/','/provider/account/','/provider/profile/','/provider/money/','/provider/campaigns/','/provider/reports/','/pricing/']:['/account/'];
  if(url.origin!==window.location.origin||!allowed.includes(url.pathname))return fallback;
  // Preserve only a known plan selection. Authentication never registers interest.
  if(realm==='provider'&&url.pathname==='/pricing/'&&url.searchParams.getAll('plan').length===1){
    const plan=url.searchParams.get('plan');
    if(plan==='pro'||plan==='enterprise')return `/pricing/?plan=${plan}`;
  }
  return url.pathname;
}
