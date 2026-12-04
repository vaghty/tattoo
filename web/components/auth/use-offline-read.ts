"use client";

import { useEffect, useState, useSyncExternalStore } from 'react';
import { siteOnline } from '@/lib/browser-request';
import type { Session } from './session-provider';

export function useOfflineRead(session: Session) {
  const views = session.views;
  const revision = useSyncExternalStore(views.subscribe, views.getVersion, () => 0);
  const [tick, expire] = useState(0);
  const until = views.until();

  useEffect(() => {
    if (!until) return;
    const timeout = setTimeout(() => expire(value => value + 1), Math.max(1, until - Date.now() + 1));
    return () => clearTimeout(timeout);
  }, [revision, tick, until]);

  return {
    unavailable: revision > 0 && (views.isUnreachable() || !siteOnline()),
    values: views.read(),
  };
}
