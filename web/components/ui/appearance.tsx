"use client";

import { useEffect, useSyncExternalStore } from 'react';
import type { Appearance, Theme } from '@/lib/appearance';
import { appearanceSnapshot, appearanceServerSnapshot, mountAppearance, setAppearance, subscribeAppearance } from '@/lib/browser-appearance';
export function useAppearance() {
  const state = useSyncExternalStore(subscribeAppearance, appearanceSnapshot, appearanceServerSnapshot);
  const [preference, theme] = state.split(':') as [Appearance, Theme];
  return { preference, theme, setAppearance };
}

export function AppearanceRuntime() {
  useEffect(mountAppearance, []);
  return null;
}

