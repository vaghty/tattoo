"use client";
import { useEffect, useState, type ComponentType } from 'react';
import { usePathname } from 'next/navigation';

// Defer the live controller until an app route needs it. Marketing/static
// documents do not request the socket chunk or add an auth/profile read.
export function InAppNotificationMount() {
  const [Controller, setController] = useState<ComponentType | null>(null);
  const path = usePathname();
  const app = path === '/' || /^\/(?:provider|account|booking|business|discover|offers|payment|wallet)(?:\/|$)/.test(path ?? '');
  useEffect(() => {
    if (!app || Controller) return;
    let active = true;
    void import('./runtime').then(mod => { if (active) setController(() => mod.InAppNotificationController); }).catch(() => {});
    return () => { active = false; };
  }, [app, Controller]);
  // Once loaded, keep it attached to the document to manage role transitions.
  return Controller ? <Controller/> : null;
}
