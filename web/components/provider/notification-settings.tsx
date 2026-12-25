"use client";
import type { SessionAPI } from '@/components/auth/session-provider';
import type { Realm } from '@/lib/api/client';
import { PreferenceSettings } from './preference-settings';
import { PushSettings } from './push-settings';

// One lazy entry avoids inflating every route's startup chunk lookup table.
// Opening account preferences does not mount the device registration UI.
export function NotificationSettings({api,realm,kind}:{api:SessionAPI;realm:Realm;kind:'account'|'device'}) {
  return kind==='account'?<PreferenceSettings api={api} realm={realm}/>:<PushSettings api={api} realm={realm}/>;
}
