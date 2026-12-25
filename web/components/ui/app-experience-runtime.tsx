"use client";
import { useEffect } from 'react';
import { mountAppearance } from '@/lib/browser-appearance';
import { ConnectionStatus } from './connection-status';
import { ViewportObserver } from './viewport';
import { InAppNotificationMount } from '../notifications/mount';

export function AppExperienceRuntime() {
  useEffect(mountAppearance, []);
  return <><ConnectionStatus/><ViewportObserver/><InAppNotificationMount/></>;
}
