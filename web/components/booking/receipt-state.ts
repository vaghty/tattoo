import type {Booking,Quote} from './types';

// A scheduling response can only be observed, never funded or manually confirmed.
export function receiptStep(booking:Booking):4|5 {
 return booking.status==='held' && booking.quote.policy_version!=='schedule-v1' &&
  booking.payment_mode!=='none' ? 4 : 5;
}

export function displayTotal(quote:Quote){
 return quote.services.some(service=>!service.price_rial) ? '' : quote.total_rial;
}

// Ignore rotating signatures, expiry and customer binding when comparing reviews.
export function needsReview(previous:Quote,next:Quote){
 if(Boolean(previous.approval_required)!==Boolean(next.approval_required))return true;
 if(previous.policy_version!=='schedule-v1' && next.policy_version!=='schedule-v1')return false;
 const snapshot=(q:Quote)=>JSON.stringify([
  q.policy_version,q.business_id,q.workspace_version,q.business_name,q.address,
  q.date,q.start,q.duration_minutes,q.total_rial,
  q.services.map(s=>[s.id,s.name,s.duration_minutes,s.price_rial])
 ]);
 return snapshot(previous)!==snapshot(next);
}
