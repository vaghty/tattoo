"use client";
import { useEffect } from 'react';
import { appearanceKey, appearanceValue } from '@/lib/appearance';
import { applyAppearance, clearAppearanceTransition, currentPreference, syncAppearance } from '@/lib/browser-appearance';
import { ConnectionStatus } from './connection-status';
import { ViewportObserver } from './viewport';
import { InAppNotificationMount } from '../notifications/mount';

export function AppExperienceRuntime() {
  useEffect(mountAppearance, []);
  return <><ConnectionStatus/><ViewportObserver/><InAppNotificationMount/></>;
}

function mountAppearance() {
  const media = matchMedia('(prefers-color-scheme: dark)');
  const preference = () => appearanceValue(document.documentElement.dataset.appearance);
  const systemChanged = () => { if (preference() === 'system') applyAppearance('system', true); };
  const storageChanged = (event: StorageEvent) => {
    if (event.key === appearanceKey || event.key === null) {
      syncAppearance(event.newValue);
    }
  };
  const returned = () => {
    if (document.visibilityState !== 'visible') return;
    applyAppearance(currentPreference(), false);
  };
  applyAppearance(preference(), false);
  if (media.addEventListener) media.addEventListener('change', systemChanged);
  else media.addListener(systemChanged);
  window.addEventListener('storage', storageChanged);
  document.addEventListener('visibilitychange', returned);
  return () => {
    if (media.removeEventListener) media.removeEventListener('change', systemChanged);
    else media.removeListener(systemChanged);
    window.removeEventListener('storage', storageChanged);
    document.removeEventListener('visibilitychange', returned);
    clearAppearanceTransition();
  };
}
