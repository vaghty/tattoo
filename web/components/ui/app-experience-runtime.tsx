"use client";
import { AppearanceRuntime } from './appearance';
import { ConnectionStatus } from './connection-status';
import { ViewportObserver } from './viewport';
import { InAppNotificationMount } from '../notifications/mount';

export function AppExperienceRuntime() {
  return <><ConnectionStatus/><AppearanceRuntime/><ViewportObserver/><InAppNotificationMount/></>;
}
