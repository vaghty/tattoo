import type { NotificationPreferences, NotificationPreferencesPatch, NotificationPushPreferences } from '../api/contract';

export const pushCategories = ['appointments','consultations','reviews','reminders','subscriptions','digest'] as const;
export const validQuietHours = (start: string, end: string) => [start,end].every(value=>/^([01][0-9]|2[0-3]):[0-5][0-9]$/.test(value)) && start !== end;

// Fail closed for unsupported versions or unconfirmed dispatch capability.
// This UI stores requested preferences, not notification delivery policy.
export function preferenceSnapshot(value: unknown): NotificationPreferences {
  const s=value as NotificationPreferences;
  if (!s || s.schema_version!==1 || s.dispatch_enforced!==false || !Number.isSafeInteger(s.version) || s.version<1 ||
      !s.push || !pushCategories.every(key=>typeof s.push[key]==='boolean') || !s.quiet_hours ||
      typeof s.quiet_hours.enabled!=='boolean' || s.quiet_hours.timezone!=='Asia/Tehran' ||
      typeof s.quiet_hours.start!=='string' || typeof s.quiet_hours.end!=='string' ||
      !validQuietHours(s.quiet_hours.start,s.quiet_hours.end)) throw new Error('Unsupported notification preferences');
  const push=Object.fromEntries(pushCategories.map(key=>[key,s.push[key]])) as NotificationPushPreferences;
  return {schema_version:1,version:s.version,push,quiet_hours:{enabled:s.quiet_hours.enabled,start:s.quiet_hours.start,end:s.quiet_hours.end,timezone:'Asia/Tehran'},dispatch_enforced:false};
}

// Only changed writable fields; never serialize a whole account document.
export function preferenceDelta(base: NotificationPreferences, draft: NotificationPreferences): NotificationPreferencesPatch | null {
  const push: NonNullable<NotificationPreferencesPatch['push']>={};
  const quiet: NonNullable<NotificationPreferencesPatch['quiet_hours']>={};
  for(const key of pushCategories) if(draft.push[key]!==base.push[key]) push[key]=draft.push[key];
  const old=base.quiet_hours, next=draft.quiet_hours;
  if(next.enabled!==old.enabled) quiet.enabled=next.enabled;
  if(next.start!==old.start) quiet.start=next.start;
  if(next.end!==old.end) quiet.end=next.end;
  const patch={...(Object.keys(push).length?{push}:{}),...(Object.keys(quiet).length?{quiet_hours:quiet}:{})};
  return Object.keys(patch).length?patch:null;
}
