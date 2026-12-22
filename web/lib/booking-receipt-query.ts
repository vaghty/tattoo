type ReceiptQuery = Pick<URLSearchParams, 'get' | 'getAll'>;

export function providerReceiptID(search: ReceiptQuery) {
  const id = search.get('id') ?? '';
  return search.getAll('realm').length === 1 && search.get('realm') === 'provider' &&
    search.getAll('id').length === 1 && /^[A-Za-z][A-Za-z0-9_]{1,100}$/.test(id) ? id : null;
}

// A malformed receipt is not a request to switch accounts or start a journey.
export function bookingReceiptRealm(search: ReceiptQuery) {
  const realms = search.getAll('realm');
  if (realms.length === 0 || (realms.length === 1 && realms[0] === 'customer')) {
    for(const key of ['request','custom','business','services','date','start','offer']){
      if(search.getAll(key).length>1)return null;
    }
    const request=search.get('request'),custom=search.get('custom');
    if(custom!==null && custom!=='0' && custom!=='1')return null;
    const ids = search.getAll('id');
    if(request!==null && (ids.length || custom==='1' || !/^[A-Za-z0-9_-]{1,120}$/.test(request)))return null;
    if(custom==='1' && ids.length)return null;
    return ids.length === 0 || (ids.length === 1 && /^[A-Za-z0-9_-]{1,120}$/.test(ids[0])) ? 'customer' : null;
  }
  return providerReceiptID(search) ? 'provider' : null;
}

export type BookingEntry =
 | {kind:'invalid'|'provider'}
 | {kind:'receipt'|'request';id:string}
 | {kind:'custom'|'standard';handle:string};

export function decodeBookingEntry(search:ReceiptQuery,tenant=''):BookingEntry {
 const realm=bookingReceiptRealm(search);
 if(!realm)return {kind:'invalid'};
 if(realm==='provider')return {kind:'provider'};
 const id=search.get('id'), request=search.get('request'), custom=search.get('custom');
 if(request)return {kind:'request',id:request};
 if(id)return {kind:'receipt',id};
 const handle=search.get('business')??tenant;
 return {kind:custom==='1'?'custom':'standard',handle};
}

export function restoreBookingStep(marker:unknown,business:string,hasQuote:boolean,hasServices:boolean){
 if(!marker||typeof marker!=='object'||!('business' in marker)||marker.business!==business||!('step' in marker))return null;
 const {step}=marker;
 if(step!==0&&step!==1&&step!==2&&step!==3)return null;
 if(!hasServices)return 0;
 return step>=2&&!hasQuote?1:step;
}
