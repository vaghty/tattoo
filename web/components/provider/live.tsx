"use client";
import { useInAppNotifications } from '@/components/notifications/context';

// Keep the calendar/workspace invalidation API while the root owns its one
// account-scoped connection across navigation. Customer revisions are never
// delivered to provider resource subscribers.
export function useProviderLive() {
  const { realm, revision, connected, online } = useInAppNotifications();
  return realm === 'provider' ? { revision, connected, online } : { revision: 0, connected: false, online };
}
