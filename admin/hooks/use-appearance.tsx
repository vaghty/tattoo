"use client";

import { useEffect, useSyncExternalStore } from 'react';
import { appearanceKey, appearanceValue } from '../../web/lib/appearance';
import { appearanceSnapshot, appearanceServerSnapshot, applyAppearance, clearAppearanceTransition, currentPreference, syncAppearance, toggleAppearance, subscribeAppearance } from '../../web/lib/browser-appearance';

export function useAppearance() {
  const state = useSyncExternalStore(subscribeAppearance, appearanceSnapshot, appearanceServerSnapshot);
  return { dark: state.endsWith(':dark'), toggleAppearance };
}
export function AppearanceRuntime() {
  useEffect(mountAppearance, []);
  return null;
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
