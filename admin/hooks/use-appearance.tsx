"use client";

import { useEffect, useSyncExternalStore } from 'react';
import { appearanceSnapshot, appearanceServerSnapshot, mountAppearance, toggleAppearance, subscribeAppearance } from '../../web/lib/browser-appearance';

export function useAppearance() {
  const state = useSyncExternalStore(subscribeAppearance, appearanceSnapshot, appearanceServerSnapshot);
  return { dark: state.endsWith(':dark'), toggleAppearance };
}
export function AppearanceRuntime() {
  useEffect(mountAppearance, []);
  return null;
}
